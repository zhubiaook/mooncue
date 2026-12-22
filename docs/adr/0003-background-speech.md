# Keep speech playing when the iPhone locks

Listening practice can span many repetitions, so an active playback sequence must continue when MoonCue enters the background or the screen locks. MyGo v0.11.1 supports playback but its default ambient audio session does not meet this requirement. Enable the iOS audio background mode and isolate playback session configuration in a small native adapter where needed, keeping decoding, repetition, timing, and UI in Go.

The iOS build must include the adapter and background mode. Verify playback on a physical device after each MyGo upgrade. Background execution is limited to active playback and never initiates clipboard reads or new lookups.
