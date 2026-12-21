# Connect directly to user-configured providers

To reuse MoonCLI settings and avoid maintaining a server, the iPhone connects directly to the user's Anthropic-compatible endpoint and Volcengine V3 speech service. Users supply their own credentials, which the app stores in iOS Keychain. Clipboard text stays on the device until the user runs an action that requires a provider.
