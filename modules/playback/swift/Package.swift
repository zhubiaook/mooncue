// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Playback",
    platforms: [.iOS(.v16)],
    products: [.library(name: "Playback", type: .dynamic, targets: ["Playback"])],
    dependencies: [],
    targets: [
        .target(name: "Playback"),
    ],
    swiftLanguageModes: [.v5]
)
