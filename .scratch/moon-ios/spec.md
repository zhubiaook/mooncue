# MoonCue for iPhone

MoonCue 1.0.0 targets personal use on iPhone. For a configured user with paste access, copying text in another app, opening MoonCue, and tapping one Home action should be enough to start work. No extra submission or mode selection is required.

## Product and project name

Use **MoonCue** for the app and **mooncue** for the project directory and Go module. MyGo adds the development suffix to produce MoonCue Dev and `com.slynxes.mooncue.dev`. Use `mooncue.settings.v1` for settings. Start with fresh settings, history, favorites and speech cache. Leave earlier installations and their data untouched.

Keep the existing crescent and speech bubble mark. MoonCLI remains the independent command-line project and the source of imported settings. Preserve its name and import format.

## Language

Use English throughout the project and app, including identifiers, comments, documentation, prompts, labels, accessibility descriptions, settings, and errors. Preserve multilingual source text and Chinese–English translation in both directions.

## Home screen

The four Home actions share one editable source text field and one results area. Tapping an action runs it immediately. Stream text results as they arrive.

Show the MoonCue mark at the top left and icon-only Ask, History, and Settings controls at the top right. Start the Home input at two lines, grow to six lines, then scroll internally. Keep Paste and Clear inside the input area. Keep the four buttons in this fixed order from left to right: Look Up, Translate, Check, Speak. Give the remaining space to scrollable, selectable results. Reclaim space when the keyboard closes. Open secondary screens from the header and omit a bottom navigation bar.

| Action | MoonCLI | Behavior |
| --- | --- | --- |
| Look Up | `vb` | Provide pronunciation, IPA, part of speech, definitions, examples, a memory tip, and related words. Include programming examples when relevant. |
| Translate | `ts` | Detect Chinese or English and offer 1–3 translations in the other language. |
| Check | `ck` | Return only “Perfect!” for natural, correct English. Otherwise explain the issue in English and suggest 1–3 rewrites. |
| Speak | `voice` / `vo` | Read the source text aloud with adjustable playback count, interval, and volume. |

Use lightweight local rules to highlight a likely action without moving the buttons. For example, suggest Look Up for a single English word. Leave the choice to the user when uncertain. Never send text to a provider to select an action.

### MoonCue identity and compact header

Combine a crescent moon and a speech bubble into one original, simple silhouette. Keep it recognizable at small sizes without lettering. Use the same geometry for both assets.

- For the iOS Home Screen, replace the generic ring in `resources/icon.png` with a 1024 × 1024 opaque square icon. Place a white mark on a blue-to-indigo gradient. Let iOS mask the corners.
- In the Home header, use a 24–26 pt monochrome mark on a transparent background. Adapt contrast in both appearances. The mark has no tap action.
- Keep the three navigation controls on one row. Use a question mark in a speech bubble for Ask, a counterclockwise clock for History and a gear for Settings. Match the outline style of the Home actions. Omit visible labels, borders and resting button backgrounds. Preserve pressed feedback, separate touch targets of at least 44 × 44 pt, and the English accessibility names Ask, History and Settings.
- Reduce the space above and below the Home header while respecting the top safe area. Preserve the existing input, action row, navigation behavior and secondary page headings.

### Bottom scrolling

Let Home results, Ask answers, History and Settings scroll to the bottom edge. Keep horizontal margins. Remove the fixed outer bottom gap so MyGo Native UI can extend vertical scroll views beneath the home indicator. Keep a small trailing gap inside the scrollable content. Use the actual system insets and avoid counting them twice.

At the end of the scroll, the last line and final controls must be fully visible and usable above the gesture area or keyboard. Keep short results at their natural height. Reclaim the space when the keyboard closes.

### Compact action row

Use four equal-width, icon-only buttons. Draw consistent 24 pt outline icons with MyGo Native UI. Keep each action name as its English accessibility label.

| Action | Icon |
| --- | --- |
| Look Up | Open book |
| Translate | Opposing arrows |
| Check | Checkmark in a circle |
| Speak | Speaker with sound waves |

Center each 48 pt visible button in its existing 68 pt high touch target. Keep the full target width and the existing horizontal separation. Use the 10 pt transparent margins above and below the button as part of the approximately 14 pt visible gap on each side of the row. No target may overlap another control or the result scroll area.

Use dark gray icons on white for idle actions, blue icons on pale blue for suggestions, white icons on solid blue for the active action, and light gray icons when disabled. Adapt contrast to dark mode. An active action takes precedence over a suggestion. Expose the selected state to assistive technology.

## Temporary questions

Ask (`q`) has a separate page. MoonCue opens on Home. Only an explicit tap on Ask opens the page. The tap navigates without submitting a question. Home suggestions never open or recommend Ask, even when the source text ends with a question mark.

Open Ask with a blank, focused question field and the keyboard visible. Provide Paste, Clear, and Send. Never read the clipboard automatically on this page, even when Auto Paste is enabled. Send submits only the current question. Replace the previous answer with a concise streamed answer in the question’s language unless instructed otherwise.

Keep the current question and answer in memory while Ask remains open, including a brief switch to another app. Back cancels pending Ask requests, stops answer playback, discards the question and answer, and restores the Home input, results, and cache. Ignore late callbacks. Clear resets Ask without leaving the page.

Exclude Ask from History, Favorites, history filters, and the Home result cache regardless of Save History. Do not persist audio generated by Listen on Ask. No migration or compatibility work for earlier development builds is required.

## Results and shortcuts

On Home, keep completed results for the current source text when switching actions. Returning to a completed text action shows its result immediately without another request. Regenerate explicitly requests a fresh result. Editing the source text invalidates the current results.

Use the highlighted Home action to identify the current result. Omit the repeated action name and its spacing from the Home result card during streaming, after completion, and when restoring a result. Also omit the Answer heading and its spacing on Ask. Keep the result content, playback status, and shortcuts available. Retain meaningful headings in History and Settings.

| Result | Shortcuts |
| --- | --- |
| Translate | Copy, speak, or share an individual translation. |
| Look Up | Replay pronunciation, copy or speak an example, or tap a related word to look it up. |
| Check | Copy or speak a rewrite, or use it as the new source text. |
| Ask | Copy, speak, or share the answer. |
| Speak | Pause, resume, stop, or restart playback. |

### Reading a vocabulary explanation

Stream the explanation as it arrives. When complete, emphasize the headword and give IPA and part of speech less visual weight. Group each numbered sense with its examples. Give the number and definition slightly heavier type. Indent examples slightly and use readable secondary text. Place a thin divider between senses. Keep Memory Tip and Related separate from the final sense. Preserve selectable text, one-tap related words and both appearances. Apply the same layout to cached and restored explanations. Preserve unrecognized content in order without guessing which sense it belongs to.

Place the speaker and copy icons to the right of a short example. Move the pair together below a long example, aligned right, when needed to keep the text readable. Both actions target only that example, excluding its formatting prefix.

### Result icons

Use consistent MyGo Native UI outline icons wherever Pronounce, Listen, Copy or Share already appears in Look Up, Translate, Check and Ask. Use a speaker, overlapping documents and an upward share arrow respectively. Keep English accessibility labels and at least 44 × 44 pt touch targets. Briefly replace Copy with a checkmark after success in the same space. Preserve clipboard safeguards and Ask privacy.

## Pronunciation and playback

On a fresh Look Up request, show the source text and its speaker immediately, before the first response token. Start automatic pronunciation when enabled and configured while streaming the English vocabulary explanation. Add IPA and part of speech to the same header as they arrive. Show the headword only once and preserve the speaker state across updates. Cancelling before the first token must leave the lookup running and must not restart audio when the response arrives. Cached and restored results remain silent until tapped. Play the source text once by default. Allow users to turn off pronunciation, adjust the playback count and volume, and replay manually. A speech failure leaves the explanation available. Replace the full-width Pronounce button with a speaker icon beside the headword. Preserve the Pronounce accessibility label and allow long words and phrases to wrap without covering the control.

The existing Look Up count (1–100, default 1) applies equally to automatic pronunciation, manual pronunciation and every example. Turning off Auto Pronunciation leaves manual playback available. Translate, Check and Ask play the selected text once per tap regardless of the Look Up and Speak counts.

In Look Up, Translate, Check and Ask, each speaker starts or cancels a whole sequence. Show a gray speaker at rest, an in-place loading indicator during preparation and a blue speaker throughout playback. Tapping the active control cancels preparation or all remaining plays. Tapping another speaker switches immediately. Only the initiating control is active, even for identical sentences. Restore idle state on completion, cancellation or failure.

Omit the audio toolbar and progress row on all four reading pages. Report speech errors in a temporary overlay with a Settings shortcut for missing configuration. Audio state changes must preserve text positions and scroll offset. Keep text generation independent of audio cancellation.

Speak starts immediately with five plays and a one-second gap by default. Display playback progress and apply the interval only between plays. Support 1–100 plays independently for Speak and Look Up and preserve MoonCLI's volume control. Remember playback preferences. Synthesize once and reuse the audio for replays.

Volume ranges from 0 to 10 with a default gain of 1. Allow a zero or positive replay interval. Continue active playback in the background and while locked, following the [background speech decision](../../docs/adr/0003-background-speech.md).

## Clipboard

Auto Paste applies only to Home. Try to fill the Home input with clipboard text on launch. When the app returns to the foreground, only import newly copied text. Protect manual edits. Keep a Paste button available and allow typing if iOS denies clipboard access. Filling the field never submits text or starts playback.

Defer receiving text through an iOS Share Extension until after the first release. Users can still share results from MoonCue.

## Appearance and history

Use a light gray background, a rounded white input area, blue accents, and a dark appearance. Show only icons for the four Home actions. Retain their English accessibility names and a clear selected state. Reduce the visible height of the action row while preserving generous, separate touch targets. Give the recovered space to the scrollable results area. Keep frequent actions visible and reveal advanced controls on demand.

Follow the system appearance. Save completed Home results and their source text on the device by default, without age or count limits. List entries newest first. Support keyword search, action filters, favorites, reuse, individual deletion, clearing history, and disabling future recording. Opening an entry restores its source text and result without a network request or autoplay. Limit the local audio cache to 100 MB and evict older audio first. Eviction leaves text history intact.

## Interruptions and recovery

Allow Stop while a request is running. Ignore duplicate taps during an active request. When the source text or action changes, cancel obsolete work and ignore late callbacks. Keep completed results for unchanged source text. On network failure preserve partial output, show an inline error, and offer Retry. Incomplete output must not count as a completed result. Offer Open Settings when configuration is missing or invalid. Keep the source text available on return.

## Configuration and deployment

Open Home on first launch, even without credentials. Offer Import from MoonCLI and manual setup. Validate each service independently. A text-only setup supports all four text actions, including silent Look Up. A speech-only setup supports Speak.

| Settings section | Fields and controls |
| --- | --- |
| Language Model | API Base URL, API Key, Model, Test Connection |
| Speech | API Key, Resource ID, Voice, optional Endpoint, Volume, Test Voice |
| Preferences | Auto Paste, Auto Pronunciation, Save History, all enabled by default |

Import the string values from the `env` object in MoonCLI's `settings.json`. Map `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_BASE_URL`, and `ANTHROPIC_MODEL` to the model settings. Map the `VOLCENGINE_TTS_` keys ending in `API_KEY`, `RESOURCE_ID`, `VOICE_TYPE`, `ENDPOINT`, and `VOLUME` to speech settings. Default to `https://openspeech.bytedance.com/api/v3/tts/unidirectional` when the speech endpoint is omitted.

Preview destination hosts and mask credentials before applying an import. Canceling or failing validation leaves existing settings unchanged. Keep credentials in Keychain and out of logs and history. Changing a host must never silently send an existing key to the new host.

Use development distribution with display name MoonCue, version 1.0.0, and bundle identifier `com.slynxes.mooncue`. Follow the decisions to [prefer MyGo Native UI](../../docs/adr/0001-prefer-mygo-native-ui.md) and [connect directly to providers](../../docs/adr/0002-connect-to-providers-directly.md). Keep MoonCLI independently usable.

## Delivery and acceptance

Tickets 01–09 document the original build. Ticket 10 supersedes the original five-button layout and shared history behavior for Ask.

1. [Build the MyGo home screen](issues/01-home.md)
2. [Handle automatic paste and manual edits](issues/02-clipboard.md)
3. [Configure providers independently](issues/03-settings.md)
4. [Stream the four text actions](issues/04-text.md)
5. [Implement pronunciation and repeated playback](issues/05-speech.md)
6. [Continue playback while locked](issues/06-background.md)
7. [Implement result shortcuts and reuse](issues/07-results.md)
8. [Store local history and manage cached audio](issues/08-history.md)
9. [Verify the development build on iPhone](issues/09-acceptance.md)
10. [Separate temporary questions from Home](issues/10-temporary-ask.md)
11. [Compact Home controls and result cards](issues/11-compact-controls.md)
12. [Improve Look Up reading and playback](issues/12-lookup-reading.md)
13. [Create the Moon icon and expand reading space](issues/13-moon-icon-and-reading-space.md)
14. [Unify the app and project under MoonCue](issues/14-mooncue-identity.md)
