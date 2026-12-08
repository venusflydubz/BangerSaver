package main

// A small, fast XML scanner made for Ableton Live Set files.
// It reports every start/end tag together with its exact byte position,
// so repairs can change only the few bytes that need changing.

import (
	"bytes"
	"fmt"
)

type xmlAttr struct {
	name, val []byte
}

type tagInfo struct {
	name      []byte
	start     int // offset of '<'
	end       int // offset of the closing '>' of the start tag
	attrs     []xmlAttr
	selfClose bool
}

type scanError struct {
	msg string
	off int
}

func (e *scanError) Error() string { return fmt.Sprintf("%s (at byte %d)", e.msg, e.off) }

func isSpace(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }

var (
	bDeclEnd    = []byte("?>")
	bCommentBeg = []byte("<!--")
	bCommentEnd = []byte("-->")
	bCdataBeg   = []byte("<![CDATA[")
	bCdataEnd   = []byte("]]>")
)

// scanXML walks the document and calls onStart / onEnd for every element.
// It returns an error if the document is cut off or the tags don't match up.
func scanXML(data []byte, onStart func(t *tagInfo), onEnd func(name []byte)) error {
	var stack [][]byte
	t := &tagInfo{attrs: make([]xmlAttr, 0, 16)}
	n := len(data)
	i := 0
	roots := 0
	cutOff := func(at int) error {
		return &scanError{"the file ends in the middle of a tag (it is cut off)", at}
	}
	for {
		j := bytes.IndexByte(data[i:], '<')
		if j < 0 {
			break
		}
		i += j
		if i+1 >= n {
			return cutOff(i)
		}
		switch data[i+1] {
		case '?':
			k := bytes.Index(data[i:], bDeclEnd)
			if k < 0 {
				return cutOff(i)
			}
			i += k + 2
			continue
		case '!':
			switch {
			case bytes.HasPrefix(data[i:], bCommentBeg):
				k := bytes.Index(data[i+4:], bCommentEnd)
				if k < 0 {
					return cutOff(i)
				}
				i += 4 + k + 3
			case bytes.HasPrefix(data[i:], bCdataBeg):
				k := bytes.Index(data[i+9:], bCdataEnd)
				if k < 0 {
					return cutOff(i)
				}
				i += 9 + k + 3
			default:
				k := bytes.IndexByte(data[i:], '>')
				if k < 0 {
					return cutOff(i)
				}
				i += k + 1
			}
			continue
		case '/':
			k := bytes.IndexByte(data[i:], '>')
			if k < 0 {
				return cutOff(i)
			}
			name := bytes.TrimSpace(data[i+2 : i+k])
			if len(stack) == 0 {
				return &scanError{fmt.Sprintf("found a stray closing tag </%s>", name), i}
			}
			top := stack[len(stack)-1]
			if !bytes.Equal(top, name) {
				return &scanError{fmt.Sprintf("the structure is scrambled: <%s> is closed by </%s>", top, name), i}
			}
			stack = stack[:len(stack)-1]
			onEnd(name)
			i += k + 1
			continue
		}

		// Start tag.
		p := i + 1
		for p < n && !isSpace(data[p]) && data[p] != '/' && data[p] != '>' {
			p++
		}
		if p >= n {
			return cutOff(i)
		}
		t.name = data[i+1 : p]
		t.start = i
		t.attrs = t.attrs[:0]
		t.selfClose = false
		for {
			for p < n && isSpace(data[p]) {
				p++
			}
			if p >= n {
				return cutOff(i)
			}
			if data[p] == '>' {
				t.end = p
				break
			}
			if data[p] == '/' {
				if p+1 < n && data[p+1] == '>' {
					t.selfClose = true
					t.end = p + 1
					break
				}
				return &scanError{"a tag is malformed", p}
			}
			a := p
			for p < n && data[p] != '=' && !isSpace(data[p]) && data[p] != '>' && data[p] != '/' {
				p++
			}
			an := data[a:p]
			for p < n && isSpace(data[p]) {
				p++
			}
			if p >= n {
				return cutOff(i)
			}
			if data[p] != '=' {
				return &scanError{"an attribute is malformed", p}
			}
			p++
			for p < n && isSpace(data[p]) {
				p++
			}
			if p >= n {
				return cutOff(i)
			}
			q := data[p]
			if q != '"' && q != '\'' {
				return &scanError{"an attribute value is malformed", p}
			}
			k := bytes.IndexByte(data[p+1:], q)
			if k < 0 {
				return cutOff(i)
			}
			t.attrs = append(t.attrs, xmlAttr{an, data[p+1 : p+1+k]})
			p = p + 1 + k + 1
		}
		if len(stack) == 0 {
			roots++
			if roots > 1 {
				return &scanError{"there is extra data after the end of the project", i}
			}
		}
		onStart(t)
		if t.selfClose {
			onEnd(t.name)
		} else {
			stack = append(stack, t.name)
		}
		i = t.end + 1
	}
	if len(stack) > 0 {
		return &scanError{fmt.Sprintf("the file ends before <%s> is closed (it is cut off)", stack[len(stack)-1]), n}
	}
	if roots == 0 {
		return &scanError{"no project data was found", 0}
	}
	return nil
}

// attrValueSpan finds the byte range of one attribute's value inside a start tag.
func attrValueSpan(data []byte, tagStart, tagEnd int, attrName string) (int, int, bool) {
	p := tagStart + 1
	for p <= tagEnd && !isSpace(data[p]) && data[p] != '/' && data[p] != '>' {
		p++
	}
	for p <= tagEnd {
		for p <= tagEnd && isSpace(data[p]) {
			p++
		}
		if p > tagEnd || data[p] == '>' || data[p] == '/' {
			return 0, 0, false
		}
		a := p
		for p <= tagEnd && data[p] != '=' && !isSpace(data[p]) {
			p++
		}
		name := data[a:p]
		for p <= tagEnd && isSpace(data[p]) {
			p++
		}
		if p > tagEnd || data[p] != '=' {
			return 0, 0, false
		}
		p++
		for p <= tagEnd && isSpace(data[p]) {
			p++
		}
		if p > tagEnd {
			return 0, 0, false
		}
		q := data[p]
		if q != '"' && q != '\'' {
			return 0, 0, false
		}
		k := bytes.IndexByte(data[p+1:tagEnd+1], q)
		if k < 0 {
			return 0, 0, false
		}
		vs, ve := p+1, p+1+k
		if string(name) == attrName {
			return vs, ve, true
		}
		p = ve + 1
	}
	return 0, 0, false
}
