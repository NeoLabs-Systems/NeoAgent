// Package feeds reads RSS and Atom documents leniently: a feed that breaks
// half way keeps the items read before the break, and unknown elements are
// ignored. Social reach reads feeds with it and routines watch them with it.
package feeds

import (
	"encoding/xml"
	"io"
	"strings"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// Feed is a parsed feed: its title and its entries in document order.
type Feed struct {
	Title string
	Items []Item
}

// Item is one entry. Text fields are trimmed; Summary is the raw text of the
// description, summary or content, which may still hold markup.
type Item struct {
	ID          string
	Title       string
	URL         string
	Summary     string
	Author      string
	PublishedAt string
}

// Parse reads an RSS or Atom document.
func Parse(body string) Feed {
	doc := parseXML(body)
	var feed Feed
	var entries []*node
	doc.descendants(func(d *node) {
		switch {
		case d.name == "item" || d.name == "entry":
			entries = append(entries, d)
		case d.name == "title" && feed.Title == "" && d.parent != nil && (d.parent.name == "channel" || d.parent.name == "feed"):
			feed.Title = jsv.Trim(d.text())
		}
	})
	for _, e := range entries {
		link := e.firstText("link")
		if link == "" {
			if l := e.find("link"); l != nil {
				link = l.attrs["href"]
			}
		}
		item := Item{
			Title:       e.firstText("title"),
			URL:         link,
			Summary:     e.firstText("description", "summary", "content"),
			Author:      e.firstText("author name", "author", "dc:creator"),
			PublishedAt: e.firstText("pubDate", "published", "updated"),
		}
		item.ID = e.firstText("guid", "id")
		if item.ID == "" {
			item.ID = cmpOr(link, item.Title)
		}
		feed.Items = append(feed.Items, item)
	}
	return feed
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// node is an element of a leniently parsed document.
type node struct {
	name   string
	attrs  map[string]string
	parent *node
	kids   []*node
	body   []piece
}

// piece is either a text run or a child element, in document order.
type piece struct {
	text  string
	child *node
}

func parseXML(raw string) *node {
	dec := xml.NewDecoder(strings.NewReader(raw))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	root := &node{}
	cur := root
	for {
		tok, err := dec.RawToken()
		if err != nil && err != io.EOF {
			// A broken feed keeps what was read.
			break
		}
		if tok == nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &node{name: qualified(t.Name), attrs: map[string]string{}, parent: cur}
			for _, a := range t.Attr {
				n.attrs[qualified(a.Name)] = a.Value
			}
			cur.kids = append(cur.kids, n)
			cur.body = append(cur.body, piece{child: n})
			cur = n
		case xml.EndElement:
			for p := cur; p != nil; p = p.parent {
				if p.name == qualified(t.Name) && p.parent != nil {
					cur = p.parent
					break
				}
			}
		case xml.CharData:
			cur.body = append(cur.body, piece{text: string(t)})
		}
		if err == io.EOF {
			break
		}
	}
	return root
}

func qualified(n xml.Name) string {
	if n.Space != "" {
		return n.Space + ":" + n.Local
	}
	return n.Local
}

func (n *node) text() string {
	var b strings.Builder
	for _, p := range n.body {
		if p.child != nil {
			b.WriteString(p.child.text())
		} else {
			b.WriteString(p.text)
		}
	}
	return b.String()
}

// descendants visits the elements below n in document order.
func (n *node) descendants(visit func(*node)) {
	for _, k := range n.kids {
		visit(k)
		k.descendants(visit)
	}
}

// find returns the first descendant with the name; a selector "a b" means a
// `b` inside an `a`.
func (n *node) find(selector string) *node {
	names := strings.Fields(selector)
	var found *node
	n.descendants(func(d *node) {
		if found != nil || d.name != names[len(names)-1] {
			return
		}
		if len(names) == 2 {
			ok := false
			for p := d.parent; p != nil && p != n.parent; p = p.parent {
				if p.name == names[0] {
					ok = true
				}
			}
			if !ok {
				return
			}
		}
		found = d
	})
	return found
}

// firstText is the trimmed text of the first selector that has any.
func (n *node) firstText(selectors ...string) string {
	for _, s := range selectors {
		if d := n.find(s); d != nil {
			if t := jsv.Trim(d.text()); t != "" {
				return t
			}
		}
	}
	return ""
}
