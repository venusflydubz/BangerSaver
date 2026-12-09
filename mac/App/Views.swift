import AppKit
import SwiftUI
import UniformTypeIdentifiers

// MARK: Look
// Matte colours taken straight from the BANGER SAVER logo, used flat:
// the logo's black outline, its chrome scale and its ice blue.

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
    static let bg = Color(hex: 0x0F1115)        // matte black
    static let surface = Color(hex: 0x181B21)   // panels
    static let surface2 = Color(hex: 0x20242B)  // secondary buttons, active row
    static let surface3 = Color(hex: 0x292E36)  // hover
    static let outline = Color(hex: 0x08090C)   // logo outline black
    static let gunmetal = Color(hex: 0x36383D)  // logo chrome, darkest
    static let steel = Color(hex: 0x586172)     // logo chrome
    static let blueGrey = Color(hex: 0x909FB4)  // logo chrome
    static let silver = Color(hex: 0xC7CAD0)    // logo chrome
    static let chrome = Color(hex: 0xE6EAF0)    // logo chrome, lightest
    static let ice = Color(hex: 0x20A0F0)       // logo ice blue
    static let iceHover = Color(hex: 0x3DB2F5)
    static let iceDown = Color(hex: 0x1588D0)
    static let amber = Color(hex: 0xE3A83E)
    static let red = Color(hex: 0xE05A50)
}

// Ice blue = good (the logo's colour), amber = attention, red = damaged.
func statusColor(_ s: String) -> Color {
    switch s {
    case "ok", "fixed", "healthy", "success": return Palette.ice
    case "partial", "unfixable", "note", "found": return Palette.amber
    case "skip", "pending", "running": return Palette.gunmetal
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

// MARK: Shapes from the logo

// Cut corners, like the angular corners of the logo letters.
struct Chamfer: Shape {
    var cut: CGFloat
    func path(in r: CGRect) -> Path {
        let c = min(cut, r.width / 2, r.height / 2)
        var p = Path()
        p.move(to: CGPoint(x: r.minX + c, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX - c, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.minY + c))
        p.addLine(to: CGPoint(x: r.maxX, y: r.maxY - c))
        p.addLine(to: CGPoint(x: r.maxX - c, y: r.maxY))
        p.addLine(to: CGPoint(x: r.minX + c, y: r.maxY))
        p.addLine(to: CGPoint(x: r.minX, y: r.maxY - c))
        p.addLine(to: CGPoint(x: r.minX, y: r.minY + c))
        p.closeSubpath()
        return p
    }
}

// The logo's four-point star glint.
struct Star: Shape {
    func path(in r: CGRect) -> Path {
        let cx = r.midX, cy = r.midY, s = r.width / 2, k = s * 0.2
        var p = Path()
        p.move(to: CGPoint(x: cx, y: cy - s))
        p.addLine(to: CGPoint(x: cx + k, y: cy - k))
        p.addLine(to: CGPoint(x: cx + s, y: cy))
        p.addLine(to: CGPoint(x: cx + k, y: cy + k))
        p.addLine(to: CGPoint(x: cx, y: cy + s))
        p.addLine(to: CGPoint(x: cx - k, y: cy + k))
        p.addLine(to: CGPoint(x: cx - s, y: cy))
        p.addLine(to: CGPoint(x: cx - k, y: cy - k))
        p.closeSubpath()
        return p
    }
}

// The logo's horizon: a long thin blade tapering to points.
struct BladeShape: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.move(to: CGPoint(x: r.minX, y: r.midY))
        p.addLine(to: CGPoint(x: r.midX, y: r.minY))
        p.addLine(to: CGPoint(x: r.maxX, y: r.midY))
        p.addLine(to: CGPoint(x: r.midX, y: r.maxY))
        p.closeSubpath()
        return p
    }
}

struct Blade: View {
    var width: CGFloat
    var body: some View {
        ZStack {
            BladeShape().fill(Palette.gunmetal).frame(width: width, height: 3.4)
            Star().fill(Palette.ice).frame(width: 12, height: 12)
        }
        .frame(width: width, height: 12)
    }
}

struct Background: View {
    var body: some View {
        Palette.bg.frame(width: 880, height: 600)
    }
}

// Flat surface with the logo's double outline (black edge, gunmetal inside).
struct PanelBG: View {
    var cut: CGFloat = 10
    var body: some View {
        ZStack {
            Chamfer(cut: cut).fill(Palette.surface)
            Chamfer(cut: cut).stroke(Palette.outline, lineWidth: 1)
            Chamfer(cut: cut - 1).stroke(Palette.gunmetal, lineWidth: 1).padding(1.5)
        }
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
        let fill = configuration.isPressed ? Palette.iceDown : (hover ? Palette.iceHover : Palette.ice)
        return configuration.label
            .font(.system(size: 14.5, weight: .semibold))
            .foregroundColor(Palette.outline)
            .frame(width: width, height: height)
            .background(Chamfer(cut: 7).fill(fill))
            .overlay(Chamfer(cut: 7).stroke(Palette.outline, lineWidth: 1))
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
        let fill = configuration.isPressed ? Palette.surface : (hover ? Palette.surface3 : Palette.surface2)
        return configuration.label
            .font(.system(size: 14.5, weight: .semibold))
            .foregroundColor(Palette.chrome)
            .frame(width: width, height: height)
            .background(Chamfer(cut: 7).fill(fill))
            .overlay(Chamfer(cut: 7).stroke(hover ? Palette.ice : Palette.gunmetal, lineWidth: 1))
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

// Check, exclamation, cross or dash.
struct StatusGlyph: Shape {
    var kind: String
    func path(in r: CGRect) -> Path {
        var p = Path()
        let cx = r.midX, cy = r.midY, s = r.width / 2
        switch kind {
        case "check":
            p.move(to: CGPoint(x: cx - s * 0.40, y: cy - s * 0.02))
            p.addLine(to: CGPoint(x: cx - s * 0.12, y: cy + s * 0.28))
            p.addLine(to: CGPoint(x: cx + s * 0.42, y: cy - s * 0.30))
        case "bang":
            p.move(to: CGPoint(x: cx, y: cy - s * 0.42))
            p.addLine(to: CGPoint(x: cx, y: cy + s * 0.08))
            p.move(to: CGPoint(x: cx, y: cy + s * 0.37))
            p.addLine(to: CGPoint(x: cx, y: cy + s * 0.37))
        case "cross":
            p.move(to: CGPoint(x: cx - s * 0.30, y: cy - s * 0.30))
            p.addLine(to: CGPoint(x: cx + s * 0.30, y: cy + s * 0.30))
            p.move(to: CGPoint(x: cx + s * 0.30, y: cy - s * 0.30))
            p.addLine(to: CGPoint(x: cx - s * 0.30, y: cy + s * 0.30))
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
                Chamfer(cut: size * 0.29).stroke(Palette.gunmetal, lineWidth: max(1.3, size * 0.11))
                Circle()
                    .trim(from: 0, to: 0.3)
                    .stroke(Palette.ice, style: StrokeStyle(lineWidth: size * 0.2, lineCap: .round))
                    .rotationEffect(.degrees(angle.truncatingRemainder(dividingBy: 360)))
                    .padding(size * 0.22)
            }
        }
        .frame(width: size, height: size)
    }
}

// Octagon badges (the logo's cut corners). solid = filled with a black glyph.
struct StatusIcon: View {
    let status: String
    var size: CGFloat = 22
    var solid: Bool = false

    var body: some View {
        Group {
            if status == "pending" {
                Chamfer(cut: size * 0.29).stroke(Palette.gunmetal, lineWidth: max(1.3, size * 0.11))
            } else if status == "running" {
                Spinner(size: size)
            } else {
                badge
            }
        }
        .frame(width: size, height: size)
    }

    private var badge: some View {
        let filled = solid || status == "fixed"
        let col: Color = status == "ok" ? Palette.steel : statusColor(status)
        let ink: Color = filled ? Palette.outline : (status == "ok" ? Palette.silver : col)
        return ZStack {
            if filled {
                Chamfer(cut: size * 0.29).fill(col)
            } else {
                Chamfer(cut: size * 0.29).stroke(col, lineWidth: max(1.3, size * 0.11))
            }
            StatusGlyph(kind: glyphKind(status))
                .stroke(ink, style: StrokeStyle(lineWidth: max(1.6, size * 0.17), lineCap: .round, lineJoin: .round))
        }
    }
}

struct Diamond: View {
    var body: some View {
        BladeShape().fill(Palette.ice).frame(width: 6, height: 6)
    }
}

func label(_ s: String) -> String { s.uppercased() }

// MARK: Screens

struct ContentView: View {
    @EnvironmentObject var m: Model
    var body: some View {
        ZStack {
            Background()
            switch m.phase {
            case .activate:
                ActivateView()
            case .activated:
                ActivatedView()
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
        VStack(spacing: 2) {
            Image(nsImage: Assets.wide)
                .resizable()
                .interpolation(.high)
                .aspectRatio(contentMode: .fit)
                .frame(width: 240)
            Blade(width: 760)
        }
        .padding(.top, 16)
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
                .frame(width: 380)
                .padding(.top, 22)
            Blade(width: 600).padding(.top, 2)
            Text("Rescue Ableton Live projects that won't open.")
                .font(.system(size: 18, weight: .semibold))
                .foregroundColor(Palette.chrome)
                .padding(.top, 8)
            Text("Fixes \u{201C}Non-unique list ids\u{201D} and other ID errors behind \u{201C}The document is corrupt\u{201D}.")
                .font(.system(size: 13))
                .foregroundColor(Palette.blueGrey)
                .padding(.top, 6)
            dropZone.padding(.top, 18)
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
                LockGlyph().stroke(Palette.steel, lineWidth: 1.4).frame(width: 10, height: 13)
                Text("Your original file is never changed. Repairs are saved as a new \u{201C}_fixed\u{201D} copy next to it.")
                    .font(.system(size: 12.5))
                    .foregroundColor(Palette.steel)
                Spacer()
                Text("Activated  \u{00B7}  v\(appVersion)").font(.system(size: 12.5)).foregroundColor(Palette.steel)
            }
            .padding(.horizontal, 40)
            .padding(.bottom, 18)
        }
        .frame(width: 880, height: 600)
    }

    private var dropZone: some View {
        let active = hoverZone || m.dropHover
        return ZStack {
            Chamfer(cut: 14).fill(active ? Color(hex: 0x171B21) : Color(hex: 0x14171C))
            Chamfer(cut: 14)
                .stroke(active ? Palette.ice : Palette.steel, style: StrokeStyle(lineWidth: 1.5, dash: [6, 4.5]))
                .padding(1)
            VStack(spacing: 0) {
                DocGlyph(arrow: true)
                    .stroke(Palette.ice, style: StrokeStyle(lineWidth: 2.2, lineCap: .round, lineJoin: .round))
                    .frame(width: 28, height: 34)
                    .padding(.top, 20)
                Text(m.dropHover ? "Let go to check it" : "Drop your .als file or project folder here")
                    .font(.system(size: 18, weight: .semibold))
                    .foregroundColor(Palette.chrome)
                    .padding(.top, 12)
                Button("Choose File\u{2026}") { m.choose() }
                    .buttonStyle(PrimaryButton(width: 172, height: 40))
                    .keyboardShortcut(.defaultAction)
                    .padding(.top, 14)
                Spacer(minLength: 0)
            }
        }
        .frame(width: 580, height: 164)
        .contentShape(Rectangle())
        .onHover { hoverZone = $0 }
        .onTapGesture { m.choose() }
    }
}

struct LockGlyph: Shape {
    func path(in r: CGRect) -> Path {
        var p = Path()
        p.addRect(CGRect(x: r.minX, y: r.minY + r.height * 0.42, width: r.width, height: r.height * 0.58))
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
        let active = step.status == "running"
        return HStack(spacing: 12) {
            StatusIcon(status: step.status, size: 22)
            Text("\(n). \(stepNames[n])")
                .font(.system(size: 14.5, weight: .semibold))
                .foregroundColor(step.status == "pending" ? Palette.steel : Palette.chrome)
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
        .background(
            ZStack(alignment: .leading) {
                Chamfer(cut: 6).fill(active ? Palette.surface2 : Color.clear)
                Rectangle().fill(active ? Palette.ice : Color.clear).frame(width: 3, height: 20)
            }
        )
    }

    private var detailColor: Color {
        switch step.status {
        case "found", "note": return Palette.amber
        case "bad": return Palette.red
        case "fixed": return Palette.ice
        default: return Palette.blueGrey
        }
    }
}

struct RunningView: View {
    @EnvironmentObject var m: Model
    var body: some View {
        VStack(spacing: 0) {
            Header()
            HStack(spacing: 14) {
                DocGlyph().stroke(Palette.ice, style: StrokeStyle(lineWidth: 2, lineCap: .round, lineJoin: .round))
                    .frame(width: 22, height: 28)
                VStack(alignment: .leading, spacing: 3) {
                    Text(m.file.isEmpty ? "Getting ready\u{2026}" : m.file)
                        .font(.system(size: 15, weight: .semibold))
                        .foregroundColor(Palette.chrome)
                        .lineLimit(1)
                        .truncationMode(.middle)
                    Text(m.folder)
                        .font(.system(size: 12))
                        .foregroundColor(Palette.steel)
                        .lineLimit(1)
                        .truncationMode(.middle)
                }
                Spacer()
                if m.count > 1 {
                    Text(label("File \(m.index) of \(m.count)"))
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
                .foregroundColor(Palette.steel)
                .lineLimit(1)
                .frame(width: 784, alignment: .leading)
            ZStack(alignment: .leading) {
                Rectangle().fill(Palette.surface2)
                Rectangle().fill(Palette.ice).frame(width: max(4, 784 * CGFloat(m.progress)))
            }
            .frame(width: 784, height: 4)
            .padding(.top, 8)
            Text("Your original file is only read, never changed.")
                .font(.system(size: 12.5))
                .foregroundColor(Palette.steel)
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
        HStack(alignment: .center, spacing: 22) {
            StatusIcon(status: r.status, size: 56, solid: true)
            VStack(alignment: .leading, spacing: 7) {
                Text(r.headline)
                    .font(.system(size: 26, weight: .semibold))
                    .foregroundColor(statusColor(r.status))
                Text(r.summary)
                    .font(.system(size: 14.5))
                    .foregroundColor(Palette.silver)
                    .lineSpacing(2)
                    .fixedSize(horizontal: false, vertical: true)
                Text(r.name)
                    .font(.system(size: 12))
                    .foregroundColor(Palette.steel)
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 26)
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
                            Text(stepNames[n]).font(.system(size: 12.5)).foregroundColor(Palette.blueGrey)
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
                Text(label((r.changes ?? []).isEmpty ? "What Banger Saver found" : "What Banger Saver changed"))
                    .font(.system(size: 12, weight: .semibold))
                    .foregroundColor(Palette.blueGrey)
                ForEach(shown, id: \.self) { l in
                    HStack(alignment: .center, spacing: 8) {
                        Diamond()
                        Text(l).font(.system(size: 12.5)).foregroundColor(Palette.silver).lineLimit(1).truncationMode(.tail)
                    }
                }
                if lines.count > shown.count {
                    Text("\u{2026}and \(lines.count - shown.count) more \u{2013} see the report.")
                        .font(.system(size: 12.5))
                        .foregroundColor(Palette.steel)
                        .padding(.leading, 14)
                }
            }
        }
        .frame(width: 786, alignment: .leading)
    }

    private var tipCard: some View {
        let name = ((r.fixedPath ?? "") as NSString).lastPathComponent
        return HStack(spacing: 14) {
            Rectangle().fill(Palette.ice).frame(width: 3, height: 36)
            Text("Next: open \(name) in Ableton \u{2013} it\u{2019}s in the same folder as your original, so all your samples are found. If it opens, save it and back up the project.")
                .font(.system(size: 13))
                .foregroundColor(Palette.silver)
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
                Text(title).font(.system(size: 13, weight: .semibold)).foregroundColor(Palette.chrome)
                Text(line).font(.system(size: 12.5)).foregroundColor(Palette.blueGrey).lineLimit(1).truncationMode(.middle)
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
                .foregroundColor(Palette.chrome)
                .padding(.top, 6)
            Text(summary).font(.system(size: 14.5)).foregroundColor(Palette.blueGrey).padding(.top, 4)
            VStack(spacing: 0) {
                ForEach(Array(m.results.prefix(7).enumerated()), id: \.offset) { i, r in
                    HStack(spacing: 12) {
                        StatusIcon(status: r.status, size: 22)
                        VStack(alignment: .leading, spacing: 2) {
                            Text(r.name).font(.system(size: 14.5, weight: .semibold)).foregroundColor(Palette.chrome).lineLimit(1)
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
                        Rectangle().fill(Palette.gunmetal).frame(height: 1).padding(.horizontal, 16)
                    }
                }
                if m.results.count > 7 {
                    Text("\u{2026}and \(m.results.count - 7) more. Each problem file has its own report in its folder.")
                        .font(.system(size: 12.5)).foregroundColor(Palette.steel).padding(.top, 8)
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

// MARK: Activation

let appVersion = (Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String) ?? ""

struct ActivateView: View {
    @EnvironmentObject var m: Model
    @FocusState private var focused: Bool

    var body: some View {
        VStack(spacing: 0) {
            Header()
            Text("Activate Banger Saver")
                .font(.system(size: 27, weight: .semibold))
                .foregroundColor(Palette.chrome)
                .padding(.top, 12)
            Text("Enter the serial key from your purchase email. You only need to do this once on this Mac.")
                .font(.system(size: 14))
                .foregroundColor(Palette.blueGrey)
                .padding(.top, 6)
            panel.padding(.top, 20)
            if !m.pending.isEmpty {
                Text("Your file will be checked as soon as you activate.")
                    .font(.system(size: 13, weight: .semibold))
                    .foregroundColor(Palette.amber)
                    .padding(.top, 16)
            }
            HStack(spacing: 8) {
                LockGlyph().stroke(Palette.steel, lineWidth: 1.4).frame(width: 10, height: 13)
                Text("Your key is checked right here on your Mac - no account or internet needed.")
                    .font(.system(size: 12.5))
                    .foregroundColor(Palette.steel)
            }
            .padding(.top, m.pending.isEmpty ? 18 : 8)
            Spacer(minLength: 0)
            HStack {
                Text("Need help? venusflydubz.com").font(.system(size: 12.5)).foregroundColor(Palette.steel)
                Spacer()
                Text("v\(appVersion)").font(.system(size: 12.5)).foregroundColor(Palette.steel)
            }
            .padding(.horizontal, 40)
            .padding(.bottom, 18)
        }
        .frame(width: 880, height: 600)
        .onAppear { DispatchQueue.main.async { focused = true } }
    }

    private var panel: some View {
        let edge: Color = !m.keyError.isEmpty ? Palette.red : (focused ? Palette.ice : Palette.steel)
        return ZStack {
            PanelBG()
            VStack(alignment: .leading, spacing: 0) {
                Text(label("Serial key"))
                    .font(.system(size: 12.5, weight: .semibold))
                    .foregroundColor(Palette.steel)
                    .padding(.top, 30)
                TextField("", text: $m.keyText, prompt: Text("BSVR-XXXX-XXXX-XXXX-XXXX").foregroundColor(Palette.gunmetal))
                    .textFieldStyle(.plain)
                    .font(.system(size: 22, weight: .semibold, design: .monospaced))
                    .foregroundColor(Palette.chrome)
                    .multilineTextAlignment(.center)
                    .disableAutocorrection(true)
                    .focused($focused)
                    .onSubmit { m.activate() }
                    .onChange(of: m.keyText) { v in
                        let up = v.uppercased()
                        if up != v { m.keyText = up }
                        if !m.keyError.isEmpty && up != m.keyErrorFor { m.keyError = "" } // cleared once they edit the key
                    }
                    .padding(.horizontal, 16)
                    .frame(width: 500, height: 58)
                    .background(Chamfer(cut: 8).fill(Color(hex: 0x14171C)))
                    .overlay(Chamfer(cut: 8).stroke(edge, lineWidth: 1.5))
                    .padding(.top, 10)
                Group {
                    if m.keyError.isEmpty {
                        Text("Dashes, spaces and capitals don't matter.")
                            .foregroundColor(Palette.steel)
                            .frame(width: 500)
                    } else {
                        HStack(alignment: .top, spacing: 8) {
                            StatusIcon(status: "bad", size: 16, solid: true)
                            Text(m.keyError).foregroundColor(Palette.red)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                        .frame(width: 500, alignment: .leading)
                    }
                }
                .font(.system(size: 13))
                .frame(height: 40, alignment: .top)
                .padding(.top, 12)
                HStack(spacing: 12) {
                    Spacer()
                    Button("Activate") { m.activate() }
                        .buttonStyle(PrimaryButton(width: 196, height: 42))
                        .keyboardShortcut(.defaultAction)
                    Button("Paste Key") { m.pasteKey(); focused = true }
                        .buttonStyle(SecondaryButton(width: 112, height: 42))
                    Spacer()
                }
                .frame(width: 500)
                .padding(.top, 8)
                Spacer(minLength: 0)
            }
        }
        .frame(width: 580, height: 250)
    }
}

struct ActivatedView: View {
    @EnvironmentObject var m: Model

    var body: some View {
        VStack(spacing: 0) {
            Header()
            ZStack {
                PanelBG()
                VStack(spacing: 0) {
                    StatusIcon(status: "fixed", size: 80, solid: true).padding(.top, 36)
                    Text("You're activated!")
                        .font(.system(size: 27, weight: .semibold))
                        .foregroundColor(Palette.chrome)
                        .padding(.top, 18)
                    Text("Thanks for buying Banger Saver. Your key is saved on this Mac, so you won't be asked again.")
                        .font(.system(size: 14))
                        .foregroundColor(Palette.blueGrey)
                        .multilineTextAlignment(.center)
                        .frame(width: 420)
                        .padding(.top, 8)
                    Text(m.maskedKey)
                        .font(.system(size: 13, weight: .semibold, design: .monospaced))
                        .foregroundColor(Palette.steel)
                        .padding(.top, 12)
                    Button(m.pending.isEmpty ? "Start Saving Bangers" : "Check My File") { m.continueAfterActivation() }
                        .buttonStyle(PrimaryButton(width: 236, height: 44))
                        .keyboardShortcut(.defaultAction)
                        .padding(.top, 18)
                    Spacer(minLength: 0)
                }
            }
            .frame(width: 500, height: 330)
            .padding(.top, 14)
            Spacer(minLength: 0)
        }
        .frame(width: 880, height: 600)
    }
}
