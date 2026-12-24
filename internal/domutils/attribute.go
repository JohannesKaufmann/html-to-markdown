package domutils

import "golang.org/x/net/html"

// SetAttribute changes the value of the attribute or adds the attribute if it does not exist.
func SetAttribute(node *html.Node, key string, value string) {
	for i := range node.Attr {
		if node.Attr[i].Key == key {
			node.Attr[i].Val = value
			return
		}
	}
	node.Attr = append(node.Attr, html.Attribute{Key: key, Val: value})
}
