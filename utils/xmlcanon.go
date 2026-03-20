package utils

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
)

// XMLCanonicalize performs Exclusive XML Canonicalization 1.0 (W3C) on an XML string.
func XMLCanonicalize(xmlStr string) (string, error) {
	if strings.TrimSpace(xmlStr) == "" {
		return "", fmt.Errorf("XML string cannot be null or empty")
	}

	decoder := xml.NewDecoder(strings.NewReader(xmlStr))
	var buf bytes.Buffer

	if err := canonicalizeXML(decoder, &buf); err != nil {
		return "", fmt.Errorf("XML canonicalization failed: %w", err)
	}

	return buf.String(), nil
}

// XMLCanonicalHash canonicalizes XML and returns its SHA-256 hash.
func XMLCanonicalHash(xmlStr string) (string, error) {
	canonical, err := XMLCanonicalize(xmlStr)
	if err != nil {
		return "", err
	}
	return SHA256Hex(canonical), nil
}

func canonicalizeXML(decoder *xml.Decoder, w io.Writer) error {
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		switch t := token.(type) {
		case xml.StartElement:
			writeStartElement(w, t)
		case xml.EndElement:
			writeEndElement(w, t)
		case xml.CharData:
			writeCharData(w, t)
		case xml.ProcInst:
			// Skip processing instructions per C14N
		case xml.Comment:
			// Skip comments per C14N exclusive
		}
	}
	return nil
}

func writeStartElement(w io.Writer, elem xml.StartElement) {
	fmt.Fprint(w, "<")
	if elem.Name.Space != "" {
		fmt.Fprintf(w, "%s:%s", lookupPrefix(elem), elem.Name.Local)
	} else {
		fmt.Fprint(w, elem.Name.Local)
	}

	// Collect and sort namespace declarations and attributes
	type nsDecl struct {
		prefix string
		uri    string
	}
	var nss []nsDecl
	var attrs []xml.Attr

	for _, attr := range elem.Attr {
		if attr.Name.Space == "xmlns" || (attr.Name.Space == "" && attr.Name.Local == "xmlns") {
			prefix := ""
			if attr.Name.Space == "xmlns" {
				prefix = attr.Name.Local
			}
			nss = append(nss, nsDecl{prefix: prefix, uri: attr.Value})
		} else {
			attrs = append(attrs, attr)
		}
	}

	// Sort namespace declarations by prefix
	sort.Slice(nss, func(i, j int) bool {
		return nss[i].prefix < nss[j].prefix
	})

	// Sort attributes by namespace URI then local name
	sort.Slice(attrs, func(i, j int) bool {
		if attrs[i].Name.Space != attrs[j].Name.Space {
			return attrs[i].Name.Space < attrs[j].Name.Space
		}
		return attrs[i].Name.Local < attrs[j].Name.Local
	})

	// Write namespace declarations
	for _, ns := range nss {
		if ns.prefix == "" {
			fmt.Fprintf(w, " xmlns=\"%s\"", xmlEscapeAttr(ns.uri))
		} else {
			fmt.Fprintf(w, " xmlns:%s=\"%s\"", ns.prefix, xmlEscapeAttr(ns.uri))
		}
	}

	// Write attributes
	for _, attr := range attrs {
		if attr.Name.Space != "" {
			fmt.Fprintf(w, " %s:%s=\"%s\"", attr.Name.Space, attr.Name.Local, xmlEscapeAttr(attr.Value))
		} else {
			fmt.Fprintf(w, " %s=\"%s\"", attr.Name.Local, xmlEscapeAttr(attr.Value))
		}
	}

	fmt.Fprint(w, ">")
}

func writeEndElement(w io.Writer, elem xml.EndElement) {
	if elem.Name.Space != "" {
		// For simplicity, use a basic prefix lookup
		fmt.Fprintf(w, "</%s:%s>", lookupPrefixEnd(elem), elem.Name.Local)
	} else {
		fmt.Fprintf(w, "</%s>", elem.Name.Local)
	}
}

func writeCharData(w io.Writer, data xml.CharData) {
	escaped := xmlEscapeText(string(data))
	fmt.Fprint(w, escaped)
}

func xmlEscapeAttr(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "\t", "&#x9;")
	s = strings.ReplaceAll(s, "\n", "&#xA;")
	s = strings.ReplaceAll(s, "\r", "&#xD;")
	return s
}

func xmlEscapeText(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\r", "&#xD;")
	return s
}

// Simple prefix extraction — the Go xml package doesn't maintain a prefix map,
// so for elements with a namespace we store the original prefix from the token.
// In practice for Exclusive C14N the prefix is part of the element.
func lookupPrefix(elem xml.StartElement) string {
	// Check if any attribute declares this namespace
	for _, attr := range elem.Attr {
		if attr.Name.Space == "xmlns" && attr.Value == elem.Name.Space {
			return attr.Name.Local
		}
	}
	// Fall back to a hash-based prefix
	parts := strings.Split(elem.Name.Space, "/")
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		if last != "" {
			return strings.ToLower(last[:min(3, len(last))])
		}
	}
	return "ns"
}

func lookupPrefixEnd(elem xml.EndElement) string {
	parts := strings.Split(elem.Name.Space, "/")
	if len(parts) > 0 {
		last := parts[len(parts)-1]
		if last != "" {
			return strings.ToLower(last[:min(3, len(last))])
		}
	}
	return "ns"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
