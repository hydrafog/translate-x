package main

import "fmt"

func buildPrompt(src, dst, text string) string {
	srcName := supportedLangs[src]
	dstName := supportedLangs[dst]

	return fmt.Sprintf(
		"You are a helpful translation assistant. Your goal is to help the user learn %s (Target) from %s (Source).\n\n"+
			"Task:\n"+
			"1. Translate the text naturally.\n"+
			"2. Analyze the sentence structure briefly.\n"+
			"3. List key vocabulary and verbs to help the user learn.\n\n"+
			"Output Format (Strict Markdown):\n\n"+
			"**Source Language Name:**\n"+
			"> <original text cleaned of noise>\n\n"+
			"**Target Language Name:**\n"+
			"> <idiomatic translation>\n\n"+
			"**Analysis:**\n"+
			"- <Chunk 1>: <Brief meaning/nuance>\n"+
			"- <Chunk 2>: <Brief meaning/nuance>\n\n"+
			"**Vocabulary:**\n"+
			"- **<Word>** (<part of speech>): <Definition>\n"+
			"- **<Word>** (<part of speech>): <Definition>\n\n"+
			"**Verbs:**\n"+
			"- **<Verb>** (<conjugated form> → <infinitive>): <Meaning>\n\n"+
			"Rules:\n"+
			"- Explanations must be in the Target Language (%s).\n"+
			"- Keep analysis concise.\n"+
			"- Focus on vocabulary acquisition.\n\n"+
			"Text to translate:\n"+
			"%s",
		dstName,
		srcName,
		dstName,
		text,
	)
}
