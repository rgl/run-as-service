package main

import (
	"os/exec"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

func getConsoleCharMap(codePage int) *charmap.Charmap {
	// see https://en.wikipedia.org/wiki/Windows_code_page.
	if codePage == 0 {
		codePage = getConsoleCodePage()
	}
	switch codePage {
	// IBM437 (aka OEM-US).
	// see https://en.wikipedia.org/wiki/Code_page_437.
	case 437:
		return charmap.CodePage437
	// Windows 1252 (extended version of Latin 1 / ISO-8859-1).
	// see https://en.wikipedia.org/wiki/Windows-1252.
	case 1252:
		return charmap.Windows1252
	default:
		return nil
	}
}

func getConsoleCodePage() int {
	chcpOutput, err := exec.Command("chcp").Output()
	if err == nil {
		text := strings.TrimSpace(string(chcpOutput))
		lastSpace := strings.LastIndex(text, " ")
		if lastSpace >= 0 {
			codePageText := text[lastSpace+1:]
			codePage, err := strconv.Atoi(codePageText)
			if err == nil {
				return codePage
			}
		}
	}
	return 0
}
