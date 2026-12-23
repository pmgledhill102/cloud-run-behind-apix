// Command vuln calls a function with a published vulnerability.
package main

import (
	"fmt"

	"golang.org/x/text/language"
)

func main() {
	tags, _, err := language.ParseAcceptLanguage("en")
	fmt.Println(tags, err)
}
