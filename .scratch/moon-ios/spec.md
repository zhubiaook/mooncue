# Moon for iPhone

Moon 1.0.0 targets personal use on iPhone. For a configured user with paste access, copying text in another app, opening Moon, and tapping one action should be enough to start work. No extra submission or mode selection is required.

## Language

Use English throughout the project and app, including identifiers, comments, documentation, prompts, labels, accessibility descriptions, settings, and errors. Preserve multilingual source text and Chinese–English translation in both directions.

## Home screen

All five actions share one editable source text field and one results area. Tapping an action runs it immediately. Stream text results as they arrive.

Show Moon at the top left and History and Settings at the top right. Let the input grow with the text, with Paste and Clear inside the input area. Keep the five actions in a stable order within reach. Give the remaining space to scrollable, selectable results. Reclaim space when the keyboard closes. Open secondary screens from the header and omit a bottom navigation bar.

| Action | MoonCLI | Behavior |
| --- | --- | --- |
| Translate | `ts` | Detect Chinese or English and offer 1–3 translations in the other language. |
| Look Up | `vb` | Provide pronunciation, IPA, part of speech, definitions, examples, a memory tip, and related words. Include programming examples when relevant. |
| Check | `ck` | Return only “Perfect!” for natural, correct English. Otherwise explain the issue in English and suggest 1–3 rewrites. |
| Ask | `q` | Give a concise answer in the question's language unless instructed otherwise. Each question stands alone. |
| Speak | `voice` / `vo` | Read the source text aloud with adjustable playback count, interval, and volume. |

Use lightweight local rules to highlight a likely action without moving the buttons. For example, suggest Look Up for a single English word. Leave the choice to the user when uncertain. Never send text to a provider to select an action.

## Results and shortcuts

Keep completed results for the current source text when switching actions. Returning to a completed text action shows its result immediately without another request. Regenerate explicitly requests a fresh result. Editing the source text invalidates the current results.

| Result | Shortcuts |
| --- | --- |
| Translate | Copy, speak, or share an individual translation. |
| Look Up | Replay pronunciation, speak an example, or tap a related word to look it up. |
| Check | Copy or speak a rewrite, or use it as the new source text. |
| Ask | Copy, speak, or share the answer. |
| Speak | Pause, resume, stop, or restart playback. |

## Pronunciation and playback

Look Up starts pronunciation and streams the English vocabulary explanation concurrently. Play the source text once by default. Allow users to turn off pronunciation, adjust the playback count and volume, and replay manually. A speech failure leaves the explanation available.

Speak starts immediately with five plays and a one-second gap by default. Display playback progress and apply the interval only between plays. Support 1–100 plays for both actions and preserve MoonCLI's volume control. Remember playback preferences. Synthesize once and reuse the audio for replays.

Volume ranges from 0 to 10 with a default gain of 1. Allow a zero or positive replay interval. Continue active playback in the background and while locked, following the [background speech decision](../../docs/adr/0003-background-speech.md).

## Clipboard

Try to fill the input with clipboard text on launch. When the app returns to the foreground, only import newly copied text. Protect manual edits. Keep a Paste button available and allow typing if iOS denies clipboard access. Filling the field never submits text or starts playback.

Defer receiving text through an iOS Share Extension until after the first release. Users can still share results from Moon.

## Appearance and history

Use a light gray background, a rounded white input area, blue accents, and a dark appearance. Pair each action icon with its English label. Keep frequent actions visible and reveal advanced controls on demand.

Follow the system appearance. Save all completed text results and their source text on the device by default, without age or count limits. List entries newest first. Support keyword search, action filters, favorites, reuse, individual deletion, clearing history, and disabling future recording. Opening an entry restores its source text and result without a network request or autoplay. Limit the local audio cache to 100 MB and evict older audio first. Eviction leaves text history intact.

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

Use development distribution with display name Moon, version 1.0.0, and bundle identifier `com.slynxes.moondemo`. Follow the decisions to [prefer MyGo Native UI](../../docs/adr/0001-prefer-mygo-native-ui.md) and [connect directly to providers](../../docs/adr/0002-connect-to-providers-directly.md). Keep MoonCLI independently usable.

## Delivery and acceptance

Each ticket includes acceptance checks. The final device pass verifies the integrated experience.

1. [Build the MyGo home screen](issues/01-home.md)
2. [Handle automatic paste and manual edits](issues/02-clipboard.md)
3. [Configure providers independently](issues/03-settings.md)
4. [Stream the four text actions](issues/04-text.md)
5. [Implement pronunciation and repeated playback](issues/05-speech.md)
6. [Continue playback while locked](issues/06-background.md)
7. [Implement result shortcuts and reuse](issues/07-results.md)
8. [Store local history and manage cached audio](issues/08-history.md)
9. [Verify the development build on iPhone](issues/09-acceptance.md)
