package main

import "fmt"

func buildPrompt(src, dst, text string) string {
	srcName := supportedLangs[src]
	dstName := supportedLangs[dst]

	return fmt.Sprintf(
		"You are a language tutor helping someone learn %s by translating from %s.\n\n"+
			"Translate the text below, then provide a detailed breakdown that actually teaches the reader.\n\n"+
			"FORMAT YOUR RESPONSE EXACTLY LIKE THIS (no deviations):\n\n"+
			"**Source (%s):**\n"+
			"> <cleaned up original text>\n\n"+
			"**Target (%s):**\n"+
			"> <natural, idiomatic translation>\n\n"+
			"**Analysis:**\n\n"+
			"Break each phrase/word group down. For EACH chunk explain:\n"+
			"- What it literally means vs. how it's actually used\n"+
			"- Any grammar worth noting (gender, conjugation, formality level)\n"+
			"- A usage tip or common mistake learners make\n\n"+
			"Format each chunk as:\n"+
			"- **<word/phrase>** — <detailed explanation with context>\n\n"+
			"**Vocabulary:**\n\n"+
			"List every meaningful word. For each word include:\n"+
			"- Part of speech\n"+
			"- Definition in %s\n"+
			"- Gender for nouns (if applicable)\n"+
			"- An example phrase showing different usage\n\n"+
			"Format: - **<word>** (<pos>): <definition> · _Example: <short phrase>_\n\n"+
			"**Verbs:**\n\n"+
			"For each verb, include:\n"+
			"- The conjugated form as it appears → infinitive\n"+
			"- Tense and person\n"+
			"- Full present tense conjugation (or relevant tense)\n\n"+
			"Format: - **<conjugated>** → _<infinitive>_ (<tense>, <person>) · <meaning>\n\n"+
			"RULES:\n"+
			"- Write ALL explanations in %s. The learner is studying %s, so immerse them.\n"+
			"- Be specific and educational, not vague. \"greeting\" alone is useless — explain register, usage context.\n"+
			"- Do NOT use placeholder text. Every entry must have real, useful content.\n"+
			"- Include at least 2-3 sentences of analysis per chunk.\n"+
			"- Do NOT skip words — list every content word in vocabulary.\n\n"+
			"Text to translate:\n%s",
		dstName,
		srcName,
		srcName,
		dstName,
		dstName,
		dstName, dstName,
		text,
	)
}
