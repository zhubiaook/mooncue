// Package playback provides the iOS audio session required for background playback.
package playback

//mygo:native
type Session interface {
	Activate() error
}

// Pasteboard exposes a change token without reading private clipboard content.
// MyGo v0.11.1 has no clipboard change watcher on iOS.
//
//mygo:native
type Pasteboard interface {
	//mygo:mainthread
	Version() int
}
