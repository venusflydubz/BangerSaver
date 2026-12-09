import AppKit
import CryptoKit
import Foundation
import UniformTypeIdentifiers

// What the checker (banger-saver-engine --json) reports.
struct FileResult: Decodable {
    var path: String
    var name: String
    var folder: String
    var status: String
    var headline: String
    var summary: String
    var fixedPath: String?
    var reportPath: String?
    var linesChanged: Int?
    var found: [String]?
    var changes: [String]?
    var notes: [String]?
    var cleanBackup: String?
    var cleanBackupPath: String?
    var cleanBackupSaved: String?
    var fixableBackup: String?
    var fixableBackupPath: String?
    var fixableBackupSaved: String?
    var newestBackup: String?
    var newestBackupPath: String?
}

struct EngineEvent: Decodable {
    var ev: String
    var n: Int?
    var title: String?
    var kind: String?
    var text: String?
    var path: String?
    var index: Int?
    var count: Int?
    var result: FileResult?
}

enum Phase { case activate, activated, home, running, result }

struct StepView {
    var status = "pending" // pending running ok fixed note found bad skip
    var detail = ""
}

let stepNames = ["", "Protect your original", "Unpack test", "Duplicate track & list IDs", "Duplicate note IDs",
                 "Automation IDs", "Track layout", "Backup folder", "Repair", "Double-check"]
let severity: [String: Int] = ["pending": 0, "running": 1, "skip": 2, "ok": 3, "fixed": 4, "note": 5, "found": 6, "bad": 7]

final class URLBox {
    var urls: [URL] = []
    let lock = NSLock()
    func add(_ u: URL) { lock.lock(); urls.append(u); lock.unlock() }
}

final class Model: ObservableObject {
    static let shared = Model()

    @Published var phase: Phase = .home
    @Published var steps = Array(repeating: StepView(), count: 10)
    @Published var file = ""
    @Published var folder = ""
    @Published var index = 0
    @Published var count = 0
    @Published var activity = ""
    @Published var results: [FileResult] = []
    @Published var notice = ""
    @Published var dropHover = false
    // Serial key activation
    @Published var keyText = ""
    @Published var keyError = ""
    var keyErrorFor = ""                 // the key the error is about
    @Published var maskedKey = ""
    @Published var pending: [URL] = []   // files dropped before activating
    private var locked = false
    private var lastURLs: [URL] = []

    private var queue: [EngineEvent] = []
    private var lastStep = Date.distantPast
    private var timer: Timer?
    private var process: Process?
    private var buffer = Data()
    private var sawDone = false

    var progress: Double {
        let done = steps[1...].filter { $0.status != "pending" && $0.status != "running" }.count
        var f = Double(done) / 9
        if count > 1 { f = (Double(max(index - 1, 0)) + f) / Double(count) }
        return f
    }

    // MARK: Starting a check

    func choose() {
        guard phase == .home || phase == .result else { return }
        let panel = NSOpenPanel()
        panel.title = "Banger Saver - pick the Ableton Live Set (.als) that won't open"
        panel.message = "Pick the .als file (or your whole project folder) that Ableton says is corrupt."
        panel.prompt = "Check"
        panel.canChooseFiles = true
        panel.canChooseDirectories = true
        panel.allowsMultipleSelection = true
        if panel.runModal() == .OK {
            run(panel.urls)
        }
    }

    func handleDrop(_ providers: [NSItemProvider]) -> Bool {
        guard phase != .running else { return false }
        let box = URLBox()
        let group = DispatchGroup()
        for p in providers where p.hasItemConformingToTypeIdentifier(UTType.fileURL.identifier) {
            group.enter()
            p.loadItem(forTypeIdentifier: UTType.fileURL.identifier, options: nil) { item, _ in
                if let d = item as? Data, let u = URL(dataRepresentation: d, relativeTo: nil) {
                    box.add(u)
                } else if let u = item as? URL {
                    box.add(u)
                }
                group.leave()
            }
        }
        group.notify(queue: .main) { [weak self] in
            self?.run(box.urls)
        }
        return true
    }

    func run(_ urls: [URL]) {
        guard !urls.isEmpty else { return }
        if phase == .activate {
            pending = urls
            return
        }
        if phase == .activated {
            pending = urls
            continueAfterActivation()
            return
        }
        guard phase != .running else { return }
        guard let engine = enginePath() else {
            notice = "Banger Saver's checker is missing from the app. Please download Banger Saver again."
            return
        }
        phase = .running
        results = []
        notice = ""
        queue = []
        file = ""
        folder = ""
        activity = "Getting ready..."
        index = 0
        count = 0
        steps = Array(repeating: StepView(), count: 10)
        lastStep = .distantPast
        sawDone = false
        locked = false
        lastURLs = urls
        buffer = Data()

        let p = Process()
        p.executableURL = URL(fileURLWithPath: engine)
        p.arguments = ["--json"] + urls.map { $0.path }
        let pipe = Pipe()
        p.standardOutput = pipe
        p.standardError = FileHandle.nullDevice
        pipe.fileHandleForReading.readabilityHandler = { [weak self] h in
            let data = h.availableData
            if data.isEmpty {
                h.readabilityHandler = nil
                return
            }
            DispatchQueue.main.async { self?.receive(data) }
        }
        p.terminationHandler = { [weak self] _ in
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.2) { self?.engineEnded() }
        }
        do {
            try p.run()
            process = p
        } catch {
            phase = .home
            notice = "Couldn't start the checker: \(error.localizedDescription)"
            return
        }
        timer?.invalidate()
        timer = Timer.scheduledTimer(withTimeInterval: 0.03, repeats: true) { [weak self] _ in self?.pump() }
    }

    // The checker is copied once into Application Support and run from there,
    // so it works the same whether or not the app was downloaded from the web.
    private var engineCache: String?

    private func enginePath() -> String? {
        if let p = engineCache, FileManager.default.isExecutableFile(atPath: p) { return p }
        engineCache = makeEnginePath()
        return engineCache
    }

    private func makeEnginePath() -> String? {
        guard let src = Bundle.main.url(forAuxiliaryExecutable: "banger-saver-engine") else { return nil }
        let fm = FileManager.default
        guard let support = try? fm.url(for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil, create: true) else {
            return src.path
        }
        let dir = support.appendingPathComponent("Banger Saver", isDirectory: true)
        try? fm.createDirectory(at: dir, withIntermediateDirectories: true)
        let version = (Bundle.main.infoDictionary?["CFBundleVersion"] as? String) ?? "0"
        guard let data = try? Data(contentsOf: src) else { return src.path }
        // Named by its contents, so an updated engine is never mixed up with an old copy.
        let digest = SHA256.hash(data: data).prefix(6).map { String(format: "%02x", $0) }.joined()
        let dst = dir.appendingPathComponent("engine-\(version)-\(digest)")
        if !fm.isExecutableFile(atPath: dst.path) {
            do {
                try data.write(to: dst, options: .atomic)
                try fm.setAttributes([.posixPermissions: 0o755], ofItemAtPath: dst.path)
            } catch {
                return src.path
            }
            // Tidy up copies from older versions.
            for f in (try? fm.contentsOfDirectory(atPath: dir.path)) ?? [] where f.hasPrefix("engine-") && f != dst.lastPathComponent {
                try? fm.removeItem(at: dir.appendingPathComponent(f))
            }
        }
        return dst.path
    }

    // MARK: Live events

    private func receive(_ data: Data) {
        buffer.append(data)
        while let nl = buffer.firstIndex(of: 0x0A) {
            let line = buffer.subdata(in: buffer.startIndex..<nl)
            buffer.removeSubrange(buffer.startIndex...nl)
            if let e = try? JSONDecoder().decode(EngineEvent.self, from: line) {
                if e.ev == "done" { sawDone = true }
                queue.append(e)
            }
        }
    }

    private func engineEnded() {
        process = nil
        if !sawDone {
            if results.isEmpty && queue.allSatisfy({ $0.ev != "result" }) {
                notice = "The checker stopped unexpectedly. Your files were not changed."
            }
            queue.append(EngineEvent(ev: "done", n: nil, title: nil, kind: nil, text: nil, path: nil, index: nil, count: nil, result: nil))
            sawDone = true
        }
    }

    // Paces the checklist so each step is visible, like the Windows version.
    private func pump() {
        let gap = count > 1 ? 0.045 : 0.15
        while let e = queue.first {
            let since = Date().timeIntervalSince(lastStep)
            if e.ev == "step" && since < gap { return }
            if (e.ev == "result" || e.ev == "done") && since < gap * 3 && count <= 1 { return }
            queue.removeFirst()
            apply(e)
            if e.ev == "step" { lastStep = Date() }
        }
    }

    private func apply(_ e: EngineEvent) {
        switch e.ev {
        case "file":
            let p = e.path ?? ""
            file = (p as NSString).lastPathComponent
            folder = (p as NSString).deletingLastPathComponent
            index = e.index ?? 1
            count = e.count ?? 1
            steps = Array(repeating: StepView(), count: 10)
            activity = ""
        case "step":
            let n = e.n ?? 0
            if n > 1 {
                for i in 1..<min(n, 10) where steps[i].status == "running" || steps[i].status == "pending" {
                    steps[i].status = "ok"
                }
            }
            if n > 0 && n < 10 {
                steps[n].status = "running"
                activity = stepNames[n] + "..."
            }
        case "line":
            let n = e.n ?? 0
            guard n > 0 && n < 10 else { return }
            let kind = e.kind ?? ""
            let text = e.text ?? ""
            switch kind {
            case "dim", "say":
                activity = text
            case "item":
                if steps[n].detail.isEmpty || steps[n].detail.hasSuffix(":") { steps[n].detail = text }
            case "ok", "fixed", "note", "found", "bad", "skip":
                let new = severity[kind] ?? 0
                let cur = severity[steps[n].status] ?? 0
                if new >= cur || steps[n].status == "running" {
                    if new > cur || steps[n].status == "running" { steps[n].status = kind }
                    steps[n].detail = text
                }
            default:
                break
            }
        case "result":
            if let r = e.result {
                for i in 1..<10 where steps[i].status == "running" || steps[i].status == "pending" {
                    steps[i].status = "ok"
                }
                results.append(r)
            }
        case "none":
            notice = e.text ?? ""
        case "locked":
            locked = true
        case "done":
            timer?.invalidate()
            timer = nil
            if locked {
                pending = lastURLs
                phase = .activate
                return
            }
            phase = results.isEmpty ? .home : .result
            NSApp.activate(ignoringOtherApps: true)
        default:
            break
        }
    }

    // MARK: Buttons

    private var first: FileResult? { results.first }

    func reveal(_ path: String?) {
        guard let path = path, !path.isEmpty else { return }
        NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: path)])
    }

    func open(_ path: String?) {
        guard let path = path, !path.isEmpty else { return }
        NSWorkspace.shared.open(URL(fileURLWithPath: path))
    }

    func showFixed() { reveal(first?.fixedPath) }
    func openReport() { open(first?.reportPath) }
    func showClean() { reveal(first?.cleanBackupPath) }
    func showNewest() { reveal(first?.newestBackupPath) }
    func openFolder() { open(first?.folder) }
    func fixBackup() {
        if let p = first?.fixableBackupPath { run([URL(fileURLWithPath: p)]) }
    }
    func again() {
        phase = .home
        results = []
        notice = ""
    }
    func row(_ i: Int) {
        guard i < results.count else { return }
        let r = results[i]
        if let f = r.fixedPath { reveal(f) } else if let rp = r.reportPath { open(rp) } else { reveal(r.path) }
    }

    // MARK: Serial key

    private struct LicenseStatus: Decodable {
        var ok: Bool
        var activated: Bool
        var key: String?
        var error: String?
    }

    // Runs the engine's licence tools (--license / --activate KEY). They are
    // quick: one key check, no network.
    private func license(_ args: [String]) -> LicenseStatus? {
        guard let engine = enginePath() else { return nil }
        let p = Process()
        p.executableURL = URL(fileURLWithPath: engine)
        p.arguments = args
        let pipe = Pipe()
        p.standardOutput = pipe
        p.standardError = FileHandle.nullDevice
        do { try p.run() } catch { return nil }
        let data = pipe.fileHandleForReading.readDataToEndOfFile()
        p.waitUntilExit()
        let line = data.split(separator: 0x0A).last.map { Data($0) } ?? data
        return try? JSONDecoder().decode(LicenseStatus.self, from: line)
    }

    /// Called once at launch: shows the activation screen if this Mac isn't activated yet.
    func checkLicense() {
        if let st = license(["--license"]), st.activated {
            maskedKey = st.key ?? ""
            if phase == .activate { phase = .home }
        } else {
            phase = .activate
        }
    }

    func activate() {
        keyText = keyText.uppercased()
        keyErrorFor = keyText
        let key = keyText.trimmingCharacters(in: .whitespacesAndNewlines)
        if key.isEmpty {
            keyError = "Type or paste your serial key first."
            return
        }
        guard let st = license(["--activate", key]) else {
            keyError = "Banger Saver's checker is missing from the app. Please download Banger Saver again."
            return
        }
        if st.ok && st.activated {
            maskedKey = st.key ?? ""
            keyError = ""
            keyText = ""
            phase = .activated
        } else {
            keyError = st.error ?? "That key isn't valid."
        }
    }

    func pasteKey() {
        if let s = NSPasteboard.general.string(forType: .string) {
            keyText = s.trimmingCharacters(in: .whitespacesAndNewlines).uppercased()
            keyError = ""
        }
    }

    func continueAfterActivation() {
        phase = .home
        if !pending.isEmpty {
            let urls = pending
            pending = []
            run(urls)
        }
    }
}
