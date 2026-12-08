import AppKit
import SwiftUI
import UniformTypeIdentifiers

// MARK: Look

extension Color {
    init(hex: UInt32, alpha: Double = 1) {
        self.init(.sRGB,
                  red: Double((hex >> 16) & 0xFF) / 255,
                  green: Double((hex >> 8) & 0xFF) / 255,
                  blue: Double(hex & 0xFF) / 255,
                  opacity: alpha)
    }
}

enum Palette {
    static let bgTop = Color(hex: 0x070A12)
    static let bgBottom = Color(hex: 0x0C1526)
    static let panel = Color(hex: 0x0E1726, alpha: 0.85)
    static let panelHi = Color(hex: 0x132036)
    static let border = Color(hex: 0x1F2E46)
    static let text = Color(hex: 0xEAF0F7)
    static let text2 = Color(hex: 0xA3B1C4)
    static let text3 = Color(hex: 0x66758C)
    static let ice = Color(hex: 0x4DB8FF)
    static let iceLight = Color(hex: 0x9AD8FF)
    static let iceDeep = Color(hex: 0x1E7FD8)
    static let green = Color(hex: 0x38D68E)
    static let amber = Color(hex: 0xF6BA45)
    static let red = Color(hex: 0xFF6464)
    static let grey = Color(hex: 0x4A586E)
    static let ink = Color(hex: 0x04101E)
}

func statusColor(_ s: String) -> Color {
    switch s {
    case "ok", "fixed", "healthy", "success": return Palette.green
    case "partial", "unfixable", "note", "found": return Palette.amber
    case "skip": return Palette.grey
    default: return Palette.red
    }
}

enum Assets {
    static func load(_ name: String) -> NSImage {
        if let u = Bundle.main.url(forResource: name, withExtension: "png"), let im = NSImage(contentsOf: u) {
            return im
        }
        return NSImage()
    }
    static let stacked = load("logo_stacked")
    static let wide = load("logo_wide")
}

struct Background: View {
    var body: some View {
        ZStack {
            LinearGradient(gradient: Gradient(colors: [Palette.bgTop, Palette.bgBottom]), startPoint: .top, endPoint: .bottom)
            Circle()
                .fill(RadialGradient(gradient: Gradient(colors: [Color(hex: 0x2E9BFF, alpha: 0.24), Color(hex: 0x2E9BFF, alpha: 0)]),
                                     center: .center, startRadius: 0, endRadius: 470))
                .frame(width: 940, height: 940)
                .scaleEffect(x: 1, y: 0.42)
                .position(x: 440, y: 76)
            Circle()
                .fill(RadialGradient(gradient: Gradient(colors: [Color(hex: 0x1E7FD8, alpha: 0.14), Color(hex: 0x1E7FD8, alpha: 0)]),
                                     center: .center, startRadius: 0, endRadius: 520))
                .frame(width: 1040, height: 1040)
                .scaleEffect(x: 1, y: 0.33)
                .position(x: 440, y: 660)
        }
        .frame(width: 880, height: 600)
    }
}

struct PanelBG: View {
    var body: some View {
        RoundedRectangle(cornerRadius: 14)
            .fill(Palette.panel)
            .overlay(RoundedRectangle(cornerRadius: 14).stroke(Palette.border, lineWidth: 1))
    }
}

struct PrimaryButton: ButtonStyle {
    var width: CGFloat = 178
    var height: CGFloat = 42
    func makeBody(configuration: Configuration) -> some View {
        PrimaryButtonBody(configuration: configuration, width: width, height: height)
    }
}

struct PrimaryButtonBody: View {
    let configuration: ButtonStyleConfiguration
    let width: CGFloat
    let height: CGFloat
    @State private var hover = false
    var body: some View {
        let colors = hover ? [Color(hex: 0x8AD5FF), Color(hex: 0x3A9CF0)] : [Color(hex: 0x6CC8FF), Color(hex: 0x2A8DE6)]
        return configuration.label
            .font(.system(size: 14.5, weight: .semibold))
            .foregroundColor(Palette.ink)
            .frame(width: width, height: height)
            .background(RoundedRectangle(cornerRadius: 9)
                .fill(LinearGradient(gradient: Gradient(colors: colors), startPoint: .top, endPoint: .bottom)))
            .overlay(RoundedRectangle(cornerRadius: 9).stroke(Color.white.opacity(0.33), lineWidth: 1))
            .shadow(color: Palette.ice.opacity(0.35), radius: 12, x: 0, y: 3)
            .opacity(configuration.isPressed ? 0.8 : 1)
            .contentShape(Rectangle())
            .onHover { hover = $0 }
    }
}

struct SecondaryButton: ButtonStyle {
    var width: CGFloat = 178
    var height: CGFloat = 42
    func makeBody(configuration: Configuration) -> some View {
        SecondaryButtonBody(configuration: configuration, width: width, height: height)
    }
}

struct SecondaryButtonBody: View {
    let configuration: ButtonStyleConfiguration
    let width: CGFloat
    let height: CGFloat
    @State private var hover = false
    var body: some View {
        configuration.label
            .font(.system(size: 14.5, weight: .semibold))
            .foregroundColor(Palette.text)
            .frame(width: width, height: height)
            .background(RoundedRectangle(cornerRadius: 9).fill(hover ? Color(hex: 0x1A2B47) : Palette.panelHi))
            .overlay(RoundedRectangle(cornerRadius: 9).stroke(hover ? Color(hex: 0x3D6A9C) : Color(hex: 0x2A3E5E), lineWidth: 1))
            .opacity(configuration.isPressed ? 0.8 : 1)
            .contentShape(Rectangle())
            .onHover { hover = $0 }
    }
}

// MARK: Glyphs

struct DocGlyph: Shape {
    var arrow = false
    func path(in r: CGRect) -> Path {
        var p = Path()
        let f = r.width * 0.32
        p.move(to: CGPoint(x: r.maxX - f, y: r.minY))
        p.addLine(to: CGPoint(x: r.minX, y: r.minY))
        p.addLine(to: CGPoint(x: r.minX, y: r.maxY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.maxY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.minY + f))
        p.addLine(to: CGPoint(x: r.maxX - f, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX - f, y: r.minY + f))
        p.addLine(to: CGPoint(x: r.maxX, y: r.minY + f))
        if arrow {
            let cx = r.midX
            p.move(to: CGPoint(x: cx, y: r.minY + r.height * 0.38))
            p.addLine(to: CGPoint(x: cx, y: r.minY + r.height * 0.78))
            p.move(to: CGPoint(x: cx - r.width * 0.2, y: r.minY + r.height * 0.60))
            p.addLine(to: CGPoint(x: cx, y: r.minY + r.height * 0.80))
            p.addLine(to: CGPoint(x: cx + r.width * 0.2, y: r.minY + r.height * 0.60))
        }
        return p
    }
}

// Check, exclamation, cross or dash inside a unit box.
struct StatusGlyph: Shape {
    var kind: String
    func path(in r: CGRect) -> Path {
        var p = Path()
        let cx = r.midX, cy = r.midY, s = r.width / 2
        switch kind {
        case "check":
            p.move(to: CGPoint(x: cx - s * 0.42, y: cy - s * 0.02))
            p.addLine(to: CGPoint(x: cx - s * 0.12, y: cy + s * 0.30))
            p.addLine(to: CGPoint(x: cx + s * 0.44, y: cy - s * 0.32))
        case "bang":
            p.move(to: CGPoint(x: cx, y: cy - s * 0.42))
            p.addLine(to: CGPoint(x: cx, y: cy + s * 0.08))
            p.move(to: CGPoint(x: cx, y: cy + s * 0.38))
            p.addLine(to: CGPoint(x: cx, y: cy + s * 0.38))
        case "cross":
            p.move(to: CGPoint(x: cx - s * 0.32, y: cy - s * 0.32))
            p.addLine(to: CGPoint(x: cx + s * 0.32, y: cy + s * 0.32))
            p.move(to: CGPoint(x: cx + s * 0.32, y: cy - s * 0.32))
            p.addLine(to: CGPoint(x: cx - s * 0.32, y: cy + s * 0.32))
        default:
            p.move(to: CGPoint(x: cx - s * 0.32, y: cy))
            p.addLine(to: CGPoint(x: cx + s * 0.32, y: cy))
        }
        return p
    }
}

func glyphKind(_ status: String) -> String {
    switch status {
    case "ok", "fixed", "healthy", "success": return "check"
    case "note", "found", "partial", "unfixable": return "bang"
    case "skip": return "dash"
    default: return "cross"
    }
}

struct Spinner: View {
    var size: CGFloat
    var body: some View {
        TimelineView(.animation) { ctx in
            let angle = ctx.date.timeIntervalSinceReferenceDate * 330
            ZStack {
                Circle().stroke(Color(hex: 0x22324A), lineWidth: size * 0.18)
                Circle()
                    .trim(from: 0, to: 0.3)
                    .stroke(Palette.ice, style: StrokeStyle(lineWidth: size * 0.18, lineCap: .round))
                    .rotationEffect(.degrees(angle.truncatingRemainder(dividingBy: 360)))
            }
            .padding(size * 0.09)
        }
        .frame(width: size, height: size)
    }
}

struct StatusIcon: View {
    let status: String
    var size: CGFloat = 22
    var body: some View {
        Group {
            if status == "pending" {
                Circle().stroke(Color(hex: 0x34435C), lineWidth: 1.5).padding(1)
            } else if status == "running" {
                Spinner(size: size)
            } else {
                badge
            }
        }
        .frame(width: size, height: size)
    }

    private var badge: some View {
        let col = status == "fixed" ? Palette.ice : statusColor(status)
        let solid = status == "fixed" || status == "success"
        return ZStack {
            if solid {
                Circle().fill(col)
            } else {
                Circle().fill(col.opacity(0.17))
                Circle().stroke(col.opacity(0.56), lineWidth: max(1, size * 0.07))
            }
            StatusGlyph(kind: glyphKind(status))
                .stroke(solid ? Palette.ink : col, style: StrokeStyle(lineWidth: max(1.6, size * 0.16), lineCap: .round, lineJoin: .round))
        }
    }
}

// MARK: Screens

struct ContentView: View {
    @EnvironmentObject var m: Model
    var body: some View {
        ZStack {
            Background()
            switch m.phase {
            case .home:
                HomeView()
            case .running:
                RunningView()
            case .result:
                if m.results.count == 1 {
                    ResultView(r: m.results[0])
                } else {
                    ResultListView()
                }
            }
        }
        .frame(width: 880, height: 600)
        .onDrop(of: [UTType.fileURL], isTargeted: $m.dropHover) { providers in
            m.handleDrop(providers)
        }
    }
}

struct Header: View {
    var body: some View {
        Image(nsImage: Assets.wide)
            .resizable()
            .interpolation(.high)
            .aspectRatio(contentMode: .fit)
            .frame(width: 250)
            .padding(.top, 20)
    }
}

struct HomeView: View {
    @EnvironmentObject var m: Model
    @State private var hoverZone = false

    var body: some View {
        VStack(spacing: 0) {
            Image(nsImage: Assets.stacked)
                .resizable()
                .interpolation(.high)
                .aspectRatio(contentMode: .fit)
                .frame(width: 392)
                .padding(.top, 24)
            Text("Rescue Ableton Live projects that won't open.")
                .font(.system(size: 18, weight: .semibold))
                .foregroundColor(Palette.text)
                .padding(.top, 2)
            Text("Fixes \u{201C}Non-unique list ids\u{201D} and other ID errors behind \u{201C}The document is corrupt\u{201D}.")
                .font(.system(size: 13))
                .foregroundColor(Palette.text2)
                .padding(.top, 6)
            dropZone.padding(.top, 20)
            if !m.notice.isEmpty {
                Text(m.notice)
                    .font(.system(size: 13))
                    .foregroundColor(Palette.amber)
                    .multilineTextAlignment(.center)
                    .frame(width: 640)
                    .padding(.top, 10)
            }
            Spacer(minLength: 0)
            HStack(spacing: 8) {
                LockGlyph().stroke(Palette.text3, lineWidth: 1.4).frame(width: 10, height: 13)
                Text("Your original file is never changed. Repairs are saved as a new \u{201C}_fixed\u{201D} copy next to it.")
                    .font(.system(size: 12.5))
                    .foregroundColor(Palette.text3)
                Spacer()
                Text("v1.1").font(.system(size: 12.5)).foregroundColor(Palette.text3)
            }
            .padding(.horizontal, 40)
            .padding(.bottom, 18)
        }
        .frame(width: 880, height: 600)
    }

    private var dropZone: some View {
        let active = hoverZone || m.dropHover
        return ZStack {
            RoundedRectangle(cornerRadius: 16).fill(Palette.ice.opacity(active ? 0.13 : 0.075))
            RoundedRectangle(cornerRadius: 16)
                .strokeBorder(Palette.ice.opacity(active ? 0.9 : 0.6), style: StrokeStyle(lineWidth: 1.6, dash: [8, 5.5]))
            VStack(spacing: 0) {
                DocGlyph(arrow: true)
                    .stroke(Palette.iceLight, style: StrokeStyle(lineWidth: 2.2, lineCap: .round, lineJoin: .round))
                    .frame(width: 28, height: 34)
                    .padding(.top, 20)
                Text(m.dropHover ? "Let go to check it" : "Drop your .als file or project folder here")
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundColor(Palette.text)
                    .padding(.top, 12)
                Button("Choose File\u{2026}") { m.choose() }
                    .buttonStyle(PrimaryButton(width: 172, height: 40))
                    .keyboardShortcut(.defaultAction)
                    .padding(.top, 16)
                Spacer(minLength: 0)
            }
        }
        .frame(width: 580, height: 168)
        .contentShape(Rectangle())
        .onHover { hoverZone = $0 }
        .onTapGesture { m.choose() }
    }
}

struct LockGlyph: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.addRoundedRect(in: CGRect(x: r.minX, y: r.minY + r.height * 0.42, width: r.width, height: r.height * 0.58), cornerSize: CGSize(width: 2, height: 2))
        p.move(to: CGPoint(x: r.minX + r.width * 0.2, y: r.minY + r.height * 0.42))
        p.addArc(center: CGPoint(x: r.midX, y: r.minY + r.height * 0.32), radius: r.width * 0.3,
                 startAngle: .degrees(180), endAngle: .degrees(0), clockwise: false)
        p.addLine(to: CGPoint(x: r.maxX - r.width * 0.2, y: r.minY + r.height * 0.42))
        return p
    }
}

struct StepRow: View {
    let n: Int
    let step: StepView
    var body: some View {
        HStack(spacing: 12) {
            StatusIcon(status: step.status, size: 22)
            Text("\(n). \(stepNames[n])")
                .font(.system(size: 14.5, weight: .semibold))
                .foregroundColor(step.status == "pending" ? Palette.text3 : Palette.text)
                .frame(width: 226, alignment: .leading)
            Text(step.detail)
                .font(.system(size: 13))
                .foregroundColor(detailColor)
                .lineLimit(1)
                .truncationMode(.tail)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 14)
        .frame(width: 800, height: 33)
        .background(RoundedRectangle(cornerRadius: 8).fill(Palette.ice.opacity(step.status == "running" ? 0.07 : 0)))
    }

    private var detailColor: Color {
        switch step.status {
        case "found", "note": return Palette.amber
        case "bad": return Palette.red
        case "fixed": return Palette.iceLight
        default: return Palette.text2
        }
    }
}

struct RunningView: View {
    @EnvironmentObject var m: Model
    var body: some View {
        VStack(spacing: 0) {
            Header()
            HStack(spacing: 14) {
                DocGlyph().stroke(Palette.iceLight, style: StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
                    .frame(width: 22, height: 28)
                VStack(alignment: .leading, spacing: 3) {
                    Text(m.file.isEmpty ? "Getting ready\u{2026}" : m.file)
                        .font(.system(size: 15, weight: .semibold))
                        .foregroundColor(Palette.text)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    Text(m.folder)
                        .font(.system(size: 12))
                        .foregroundColor(Palette.text3)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                Spacer()
                if m.count > 1 {
                    Text("File \(m.index) of \(m.count)")
                        .font(.system(size: 13, weight: .semibold))
                        .foregroundColor(Palette.ice)
                }
            }
            .padding(.horizontal, 22)
            .frame(width: 800, height: 58)
            .background(PanelBG())
            .padding(.top, 10)
            VStack(spacing: 3) {
                ForEach(1..<10) { n in
                    StepRow(n: n, step: m.steps[n])
                }
            }
            .padding(.top, 12)
            Spacer(minLength: 0)
            Text(m.activity)
                .font(.system(size: 12.5))
                .foregroundColor(Palette.text3)
                .lineLimit(1)
                .frame(width: 784, alignment: .leading)
            ZStack(alignment: .leading) {
                Capsule().fill(Color(hex: 0x16233A))
                Capsule()
                    .fill(LinearGradient(gradient: Gradient(colors: [Palette.iceDeep, Palette.iceLight]), startPoint: .leading, endPoint: .trailing))
                    .frame(width: max(6, 784 * CGFloat(m.progress)))
            }
            .frame(width: 784, height: 6)
            .padding(.top, 8)
            Text("Your original file is only read, never changed.")
                .font(.system(size: 12.5))
                .foregroundColor(Palette.text3)
                .frame(width: 784, alignment: .leading)
                .padding(.top, 8)
                .padding(.bottom, 16)
        }
        .frame(width: 880, height: 600)
    }
}

struct ResultView: View {
    let r: FileResult
    @EnvironmentObject var m: Model

    var body: some View {
        VStack(spacing: 0) {
            Header()
            statusCard.padding(.top, 10)
            stepGrid.padding(.top, 14)
            details.padding(.top, 10)
            Spacer(minLength: 0)
            if r.status == "fixed" || r.status == "partial" {
                tipCard
            } else {
                backupCard
            }
            buttons.padding(.top, 14).padding(.bottom, 20)
        }
        .frame(width: 880, height: 600)
    }

    private var statusCard: some View {
        HStack(alignment: .top, spacing: 22) {
            ZStack {
                Circle().fill(statusColor(r.status).opacity(0.22)).frame(width: 96, height: 96).blur(radius: 16)
                StatusIcon(status: (r.status == "fixed" || r.status == "healthy") ? "success" : r.status, size: 60)
            }
            .frame(width: 64, height: 64)
            .padding(.top, 6)
            VStack(alignment: .leading, spacing: 7) {
                Text(r.headline)
                    .font(.system(size: 26, weight: .semibold))
                    .foregroundColor(statusColor(r.status))
                Text(r.summary)
                    .font(.system(size: 14.5))
                    .foregroundColor(Palette.text2)
                    .lineSpacing(2)
                    .fixedSize(horizontal: false, vertical: true)
                Text(r.name)
                    .font(.system(size: 12))
                    .foregroundColor(Palette.text3)
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 24)
        .padding(.vertical, 16)
        .frame(width: 800, alignment: .leading)
        .background(PanelBG())
    }

    private var stepGrid: some View {
        VStack(alignment: .leading, spacing: 6) {
            ForEach(0..<3) { row in
                HStack(spacing: 0) {
                    ForEach(1..<4) { col in
                        let n = row * 3 + col
                        let st = overviewStatus(n, r.status, m.steps[n].status)
                        HStack(spacing: 8) {
                            StatusIcon(status: st, size: 16)
                            Text(stepNames[n]).font(.system(size: 12.5)).foregroundColor(Palette.text2)
                        }
                        .frame(width: 262, alignment: .leading)
                    }
                }
            }
        }
        .frame(width: 786, alignment: .leading)
    }

    private var detailLines: [String] {
        var lines = (r.changes ?? []).isEmpty ? (r.found ?? []) : (r.changes ?? [])
        lines += r.notes ?? []
        return lines
    }

    private var details: some View {
        let lines = detailLines
        let shown = Array(lines.prefix(3))
        return VStack(alignment: .leading, spacing: 4) {
            if !lines.isEmpty {
                Text((r.changes ?? []).isEmpty ? "What Banger Saver found" : "What Banger Saver changed")
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundColor(Palette.text)
                ForEach(shown, id: \.self) { l in
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Circle().fill(Palette.ice).frame(width: 4.5, height: 4.5)
                        Text(l).font(.system(size: 12.5)).foregroundColor(Palette.text2).lineLimit(1).truncationMode(.tail)
                    }
                }
                if lines.count > shown.count {
                    Text("\u{2026}and \(lines.count - shown.count) more \u{2013} see the report.")
                        .font(.system(size: 12.5))
                        .foregroundColor(Palette.text3)
                        .padding(.leading, 12)
                }
            }
        }
        .frame(width: 786, alignment: .leading)
    }

    private var tipCard: some View {
        let name = ((r.fixedPath ?? "") as NSString).lastPathComponent
        return HStack(spacing: 14) {
            RoundedRectangle(cornerRadius: 2).fill(Palette.ice).frame(width: 4, height: 40)
            Text("Next: open \(name) in Ableton \u{2013} it\u{2019}s in the same folder as your original, so all your samples are found. If it opens, save it and back up the project.")
                .font(.system(size: 13))
                .foregroundColor(Palette.text2)
                .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 14)
        .frame(width: 800, height: 58)
        .background(PanelBG())
    }

    @ViewBuilder private var backupCard: some View {
        if (r.status == "damaged" || r.status == "unfixable"), let name = r.fixableBackup {
            card(title: "Newer backup Banger Saver can fix", line: "\(name)  \u{00B7}  saved \(r.fixableBackupSaved ?? "")",
                 label: "Fix This Backup") { m.fixBackup() }
        } else if r.status != "healthy", let name = r.cleanBackup {
            card(title: "Your newest clean backup", line: "\(name)  \u{00B7}  saved \(r.cleanBackupSaved ?? "")",
                 label: "Show Backup") { m.showClean() }
        } else if r.status == "healthy", let name = r.newestBackup {
            card(title: "If Ableton still refuses it, try your newest backup", line: name, label: "Show Backup") { m.showNewest() }
        }
    }

    private func card(title: String, line: String, label: String, action: @escaping () -> Void) -> some View {
        HStack {
            VStack(alignment: .leading, spacing: 3) {
                Text(title).font(.system(size: 13, weight: .semibold)).foregroundColor(Palette.text)
                Text(line).font(.system(size: 12.5)).foregroundColor(Palette.text2).lineLimit(1).truncationMode(.middle)
            }
            Spacer()
            Button(label, action: action).buttonStyle(SecondaryButton(width: 150, height: 36))
        }
        .padding(.horizontal, 20)
        .frame(width: 800, height: 58)
        .background(PanelBG())
    }

    @ViewBuilder private var buttons: some View {
        HStack(spacing: 12) {
            switch r.status {
            case "fixed", "partial":
                Button("Show Fixed File") { m.showFixed() }.buttonStyle(PrimaryButton()).keyboardShortcut(.defaultAction)
                Button("Open Report") { m.openReport() }.buttonStyle(SecondaryButton())
                Button("Check Another File") { m.again() }.buttonStyle(SecondaryButton()).keyboardShortcut(.cancelAction)
            case "healthy":
                Button("Check Another File") { m.again() }.buttonStyle(PrimaryButton()).keyboardShortcut(.defaultAction)
            default:
                Button(r.status == "notals" || r.status == "error" ? "Try Another File" : "Check Another File") { m.again() }
                    .buttonStyle(PrimaryButton()).keyboardShortcut(.defaultAction)
                if r.reportPath != nil {
                    Button("Open Report") { m.openReport() }.buttonStyle(SecondaryButton())
                }
            }
            Spacer()
        }
        .frame(width: 800)
    }
}

struct ResultListView: View {
    @EnvironmentObject var m: Model

    private var summary: String {
        let order = ["fixed", "partial", "healthy", "damaged", "unfixable", "notals", "error"]
        return order.compactMap { k -> String? in
            let c = m.results.filter { $0.status == k }.count
            return c > 0 ? countLabel(k, c) : nil
        }.joined(separator: "  \u{00B7}  ")
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack { Spacer(); Header(); Spacer() }
            Text("Checked \(m.results.count) files")
                .font(.system(size: 26, weight: .semibold))
                .foregroundColor(Palette.text)
                .padding(.top, 8)
            Text(summary).font(.system(size: 14.5)).foregroundColor(Palette.text2).padding(.top, 4)
            VStack(spacing: 0) {
                ForEach(Array(m.results.prefix(7).enumerated()), id: \.offset) { i, r in
                    HStack(spacing: 12) {
                        StatusIcon(status: r.status, size: 22)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(r.name).font(.system(size: 14.5, weight: .semibold)).foregroundColor(Palette.text).lineLimit(1)
                            Text(rowLine(r)).font(.system(size: 12.5)).foregroundColor(statusColor(r.status))
                        }
                        Spacer()
                        if r.fixedPath != nil {
                            Button("Show Fixed File") { m.row(i) }.buttonStyle(SecondaryButton(width: 150, height: 32))
                        } else if r.reportPath != nil {
                            Button("Open Report") { m.row(i) }.buttonStyle(SecondaryButton(width: 150, height: 32))
                        }
                    }
                    .padding(.horizontal, 18)
                    .frame(height: 46)
                    if i < min(m.results.count, 7) - 1 {
                        Rectangle().fill(Color(hex: 0x1A273C)).frame(height: 1).padding(.horizontal, 16)
                    }
                }
                if m.results.count > 7 {
                    Text("\u{2026}and \(m.results.count - 7) more. Each problem file has its own report in its folder.")
                        .font(.system(size: 12.5)).foregroundColor(Palette.text3).padding(.top, 8)
                }
                Spacer(minLength: 0)
            }
            .frame(width: 800, height: 330, alignment: .top)
            .background(PanelBG())
            .padding(.top, 14)
            Spacer(minLength: 0)
            HStack(spacing: 12) {
                Button("Check Another") { m.again() }.buttonStyle(PrimaryButton()).keyboardShortcut(.defaultAction)
                Button("Open Folder") { m.openFolder() }.buttonStyle(SecondaryButton())
            }
            .padding(.bottom, 20)
        }
        .padding(.horizontal, 40)
        .frame(width: 880, height: 600, alignment: .leading)
    }
}

// The icon a step gets on the result screen. On a successful repair, the steps
// that found the problem show as repaired; notes like "no backups" stay neutral.
func overviewStatus(_ step: Int, _ fileStatus: String, _ stepStatus: String) -> String {
    var st = stepStatus
    if st == "pending" || st == "running" || st.isEmpty { st = "ok" }
    if fileStatus == "fixed" || fileStatus == "partial" || fileStatus == "healthy" {
        if (3...5).contains(step) && (st == "found" || st == "note") && !(fileStatus == "partial" && step == 5) {
            return "fixed"
        }
        if step == 7 && st == "note" { return "skip" }
    }
    return st
}

func rowLine(_ r: FileResult) -> String {
    if r.status == "fixed", let f = r.fixedPath {
        return "Fixed! Saved as " + (f as NSString).lastPathComponent
    }
    return r.headline
}

func countLabel(_ status: String, _ n: Int) -> String {
    switch status {
    case "partial": return "\(n) partly fixed"
    case "healthy": return "\(n) OK"
    case "unfixable": return "\(n) can't be fixed"
    case "notals": return n == 1 ? "1 not a Live Set" : "\(n) not Live Sets"
    case "error": return n == 1 ? "1 error" : "\(n) errors"
    default: return "\(n) \(status)"
    }
}
