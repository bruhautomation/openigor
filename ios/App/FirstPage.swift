import AVFoundation
import SwiftUI

/// What the system lets the app do, and how it stays in front.
struct FirstPage: View {
    let open: (_ demo: Bool) -> Void

    @State private var microphone = AVAudioSession.sharedInstance().recordPermission
    @State private var camera = DeviceEye.allowed
    @State private var guided = UIAccessibility.isGuidedAccessEnabled
    @State private var log: String?

    private static let ground = Color(red: 0x12 / 255, green: 0x16 / 255, blue: 0x15 / 255)
    private static let card = Color.white.opacity(0.06), soft = Color.white.opacity(0.62), green = Color(red: 0x4f / 255, green: 0xd6 / 255, blue: 0xa0 / 255)

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 10) {
                Text("Igor").font(.largeTitle.bold())
                Text("What this app may do. Everything can be changed later in Settings.").foregroundColor(FirstPage.soft).padding(.bottom, 10)

                row("Microphone", "To hear its wake word. While it is off, the panel works without a voice.",
                    done: microphone == .granted ? "Allowed" : nil, act: microphone == .denied ? "Settings" : "Allow") {
                    if microphone == .denied { return settings() }
                    AVAudioSession.sharedInstance().requestRecordPermission { _ in
                        DispatchQueue.main.async { look() }
                    }
                }
                row("Camera", "Only if you want its pictures in Home Assistant. It stays off until you turn it on in the panel's settings.", done: camera ? "Allowed" : nil,
                    act: AVCaptureDevice.authorizationStatus(for: .video) == .notDetermined ? "Allow" : "Settings") {
                    if AVCaptureDevice.authorizationStatus(for: .video) != .notDetermined { return settings() }
                    AVCaptureDevice.requestAccess(for: .video) { _ in DispatchQueue.main.async { look() } }
                }
                row("Local network", "So that Home Assistant finds this device. The system asks when the panel opens for the first time.", act: "Settings", settings)
                row("Stay in front", "Igor works, and keeps the screen on, only while it is in front. Turn on Guided Access in Settings, under Accessibility, and set its Display Auto-Lock to Never. Then open the panel and press the top button, or the Home button where there is one, three times.",
                    done: guided ? "On" : nil, act: "Settings", settings)

                Button { open(false) } label: {
                    Text("Open the panel").font(.headline).foregroundColor(FirstPage.ground).frame(maxWidth: .infinity, minHeight: 52)
                        .background(FirstPage.green).clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
                }.padding(.top, 14)
                Text("Igor Hub, the Igor app in Home Assistant, finds this device by itself and sets it up. Without it: Settings, Devices & services. To come back to this page, hold the app's icon. This is Igor for iPad and iPhone \(Igor.version).")
                    .font(.footnote).foregroundColor(FirstPage.soft)

                Button { open(true) } label: {
                    Text("Try a demo without Home Assistant").font(.headline).frame(maxWidth: .infinity, minHeight: 52)
                        .background(Color.white.opacity(0.1)).clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
                }.padding(.top, 10)
                Text("A made-up house to look around in. It ends when you leave it.").font(.footnote).foregroundColor(FirstPage.soft).padding(.bottom, 10)
                if let log {
                    Text(log).font(.system(size: 11, design: .monospaced)).foregroundColor(FirstPage.soft).textSelection(.enabled)
                } else {
                    Button("What it wrote down last") { log = Igor.said.isEmpty ? "Nothing since the app was opened" : Igor.said }.font(.footnote).foregroundColor(FirstPage.soft)
                }
            }
            .foregroundColor(.white)
            .frame(maxWidth: 560)
            .padding(24)
            .frame(maxWidth: .infinity)
        }
        .background(FirstPage.ground.ignoresSafeArea())
        .onReceive(NotificationCenter.default.publisher(for: UIApplication.didBecomeActiveNotification)) { _ in look() }
        .onReceive(NotificationCenter.default.publisher(for: UIAccessibility.guidedAccessStatusDidChangeNotification)) { _ in look() }
    }

    private func look() {
        microphone = AVAudioSession.sharedInstance().recordPermission
        camera = DeviceEye.allowed
        guided = UIAccessibility.isGuidedAccessEnabled
    }

    private func settings() {
        if let u = URL(string: UIApplication.openSettingsURLString) { UIApplication.shared.open(u) }
    }

    private func row(_ name: String, _ help: String, done: String? = nil, act: String, _ go: @escaping () -> Void) -> some View {
        HStack(spacing: 14) {
            VStack(alignment: .leading, spacing: 3) {
                Text(name).font(.headline)
                Text(help).font(.subheadline).foregroundColor(FirstPage.soft).fixedSize(horizontal: false, vertical: true)
            }
            Spacer(minLength: 0)
            if let done {
                Text(done).foregroundColor(FirstPage.green)
            } else {
                Button(act, action: go).padding(.horizontal, 16).frame(minHeight: 44).background(Color.white.opacity(0.1)).clipShape(Capsule())
            }
        }
        .padding(16)
        .background(FirstPage.card)
        .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
    }
}
