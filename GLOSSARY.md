# MoonCue

MoonCue helps people translate between Chinese and English, learn vocabulary, check English sentences, ask questions, and listen to text.

## Language

**Source text**
The exact text the user submits to an action. It may be a word, phrase, sentence, passage, or question.
_Avoid_ — prompt, search term

**Vocabulary explanation**
A description of the meanings and uses of an English word or phrase in the **source text**, with examples.
_Avoid_ — translation, answer

**Sense**
One distinct meaning of a word or phrase in a **vocabulary explanation**. Each example illustrates a particular sense.
_Avoid_ — entry, translation

**Pronunciation**
The **source text** spoken aloud during a vocabulary lookup. It excludes the **vocabulary explanation**.
_Avoid_ — spoken explanation

**Replay**
Another playback of the same audio.
_Avoid_ — new synthesis

**Temporary question**
A one-off question submitted through Ask. Its answer is independent of previous questions. Neither the question nor the answer becomes a **history** entry.
_Avoid_ — chat thread, conversation

**History**
A record of completed Home actions, including their **source text** and results. Unsubmitted drafts and **temporary questions** stay out of history.
_Avoid_ — clipboard history, chat history

**Favorite**
A saved entry in **history** that the user marks for quick review.
_Avoid_ — bookmark, pinned query
