package main

import (
	"fmt"
	"strings"
)

func main() {
	m := appModel{
		cfg: tuiConfig{
			srcCode: "fr",
			dstCode: "ro",
		},
		state:       stateResult,
		cleanSource: "Salut, comment ça va ?",
		translation: "Salut, ce mai faci ?",
		response: `**Source Language Name:**
> Salut, comment ça va ?

**Target Language Name:**
> Salut, ce mai faci ?

**Analysis:**
- Salut: Greeting (Hello/Hi)
- comment: How
- ça va: Literally "it goes", used for "how are you"

**Vocabulary:**
- **Salut** (noun/interj): greeting
- **comment** (adv): how

**Verbs:**
- **aller** (va -> aller): to go`,
		w: 80,
		h: 24,
	}

	// Mocking vpReady to false so it uses direct renderBody
	m.vpReady = false 

	fmt.Print(m.View())
}
