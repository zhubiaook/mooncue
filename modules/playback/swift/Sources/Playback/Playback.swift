import AVFoundation

func makeSession() throws -> any Session { NativeSession() }

final class NativeSession: Session {
    func activate() throws {
        let session = AVAudioSession.sharedInstance()
        try session.setCategory(.playback, mode: .spokenAudio)
        try session.setActive(true)
    }
}

import UIKit

func makePasteboard() throws -> any Pasteboard { NativePasteboard() }

final class NativePasteboard: Pasteboard {
    @MainActor func version() -> Int { UIPasteboard.general.changeCount }
}
