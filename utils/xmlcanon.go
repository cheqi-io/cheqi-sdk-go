package utils

import (
	"fmt"
	"strings"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"
)

// XMLCanonicalize applies the Java SDK's whitespace normalization and exclusive
// XML canonicalization 1.0, preserving namespace prefixes used in UBL.
func XMLCanonicalize(xmlStr string) (string, error) {
	doc := etree.NewDocument()
	doc.ReadSettings.ValidateInput = true
	if err := doc.ReadFromString(xmlStr); err != nil {
		return "", err
	}
	root := doc.Root()
	if root == nil || len(doc.ChildElements()) != 1 {
		return "", fmt.Errorf("XML must contain one root element")
	}
	stripWhitespace(root)
	canonical, err := dsig.MakeC14N10ExclusiveCanonicalizerWithPrefixList("").Canonicalize(root)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	seenRoot := false
	for _, token := range doc.Child {
		switch child := token.(type) {
		case *etree.Element:
			result.Write(canonical)
			seenRoot = true
		case *etree.ProcInst:
			if child.Target == "xml" {
				continue
			}
			if seenRoot {
				result.WriteByte('\n')
			}
			result.WriteString("<?" + child.Target)
			if child.Inst != "" {
				result.WriteString(" " + child.Inst)
			}
			result.WriteString("?>")
			if !seenRoot {
				result.WriteByte('\n')
			}
		case *etree.CharData:
			if strings.TrimSpace(child.Data) != "" {
				return "", fmt.Errorf("unexpected text outside XML root")
			}
		}
	}
	return result.String(), nil
}
func stripWhitespace(e *etree.Element) {
	for i := len(e.Child) - 1; i >= 0; i-- {
		switch child := e.Child[i].(type) {
		case *etree.CharData:
			if strings.Trim(child.Data, " \r\n\t") == "" {
				e.RemoveChildAt(i)
			}
		case *etree.Element:
			stripWhitespace(child)
		}
	}
}
func XMLCanonicalHash(xmlStr string) (string, error) {
	canonical, err := XMLCanonicalize(xmlStr)
	if err != nil {
		return "", err
	}
	return SHA256Hex(canonical), nil
}
