# Moon

Moon helps people translate between Chinese and English, learn vocabulary, check English sentences, ask questions, and listen to text.

## Language

**Source text**
The exact text the user submits to an action. It may be a word, phrase, sentence, passage, or question.
_Avoid_ — prompt, search term

**Vocabulary explanation**
A description of the meanings and uses of an English word or phrase in the **source text**, with examples.
_Avoid_ — translation, answer

**Pronunciation**
The **source text** spoken aloud during a vocabulary lookup. It excludes the **vocabulary explanation**.
_Avoid_ — spoken explanation

**Replay**
Another playback of the same audio.
_Avoid_ — new synthesis

**History**
A record of actions the user ran, including their **source text** and results. Text that was only pasted or edited stays out of history.
_Avoid_ — clipboard history, chat history

**Favorite**
A saved entry in **history** that the user marks for quick review.
_Avoid_ — bookmark, pinned query
