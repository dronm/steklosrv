package parser

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

func parsePropFloat(propName, propVal string) *float64 {
	propVal = strings.ReplaceAll(propVal, ",", ".")
	f, err := strconv.ParseFloat(propVal, 64)
	if err != nil {
		slog.Error("parsePropFloat", "propName", propName, "propVal", "propVal")
		return nil
	}
	return &f
}

func getDirectText(sel *goquery.Selection) string {
	var sb strings.Builder

	for _, node := range sel.Nodes {
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if child.Type == html.TextNode {
				sb.WriteString(child.Data)
			}
		}
	}

	return strings.TrimSpace(sb.String())
}

func trimTrailingNonDigits(s string) string {
	var result []rune
	for _, r := range s {
		if r == ' ' {
			continue
		}
		if !unicode.IsDigit(r) {
			break
		}
		result = append(result, r)
	}
	return string(result)
}

func parseEnvInt(name string) (int, error) {
	valStr := os.Getenv(name)
	if valStr == "" {
		return 0, fmt.Errorf("%s not set", name)
	}
	return strconv.Atoi(valStr)
}
