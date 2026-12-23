// Package lazyload provides a plugin for images that are lazy loaded with JavaScript,
// where the actual url is in an attribute like "data-src".
package lazyload

import (
	"strings"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/domutils"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/textutils"
	"golang.org/x/net/html"
)

// The attributes used by the popular libraries & wordpress plugins.
// If there are multiple, the first one is used.
var (
	defaultSrcAttributes    = []string{"data-src", "data-original", "data-lazy-src"}
	defaultSrcsetAttributes = []string{"data-srcset", "data-lazy-srcset"}
)

type option func(p *lazyloadPlugin)

// WithImageSrcAttributes adds more attributes that contain the url of the image,
// for websites that use their own name (e.g. "data-image-url").
//
// They are checked before the default attributes (e.g. "data-src").
func WithImageSrcAttributes(attributes ...string) option {
	return func(p *lazyloadPlugin) {
		for _, attribute := range attributes {
			// The html parser also changes the attributes to lowercase
			p.srcAttributes = append(p.srcAttributes, strings.ToLower(attribute))
		}
	}
}

type lazyloadPlugin struct {
	srcAttributes []string
}

// NewLazyloadPlugin uses the actual url for images that are lazy loaded with JavaScript.
//
// For example `<img src="/blank.gif" data-src="/cat.jpg">` is converted to `![](/cat.jpg)`
//
// If there is no url at all, it uses the image from the `<noscript>` that follows.
func NewLazyloadPlugin(opts ...option) converter.Plugin {
	plugin := &lazyloadPlugin{}
	for _, opt := range opts {
		opt(plugin)
	}

	// The custom attributes are more specific, so they come first
	plugin.srcAttributes = append(plugin.srcAttributes, defaultSrcAttributes...)

	return plugin
}

func (p *lazyloadPlugin) Name() string {
	return "lazyload"
}

func (p *lazyloadPlugin) Init(conv *converter.Converter) error {
	// Needs to run before:
	//  - the base plugin (early), since that removes the noscript elements
	//  - the commonmark plugin, since that removes the images without a src
	conv.Register.PreRenderer(p.handlePreRender, converter.PriorityEarly-10)

	return nil
}

// isUsable checks that the value of a lazy attribute can be used as the url (or srcset).
func isUsable(value string) bool {
	// Sometimes there is also a placeholder in the lazy attribute
	if value == "" || textutils.IsDataURI(value) {
		return false
	}

	// A url can't contain a "{", so this is meant for the JavaScript.
	// For example a template ("/cat_{width}.jpg") or json.
	return !strings.Contains(value, "{")
}

// useLazyAttribute does the same as the JavaScript on the website:
// It overrides the attribute (e.g. "src") with the value of the first lazy attribute (e.g. "data-src").
func useLazyAttribute(node *html.Node, key string, lazyAttributes []string) {
	for _, lazyAttribute := range lazyAttributes {
		value := strings.TrimSpace(dom.GetAttributeOr(node, lazyAttribute, ""))
		if isUsable(value) {
			domutils.SetAttribute(node, key, value)
			return
		}
	}
}

func nameIsImageOrSource(node *html.Node) bool {
	name := dom.NodeName(node)
	return name == "img" || name == "source"
}

func (p *lazyloadPlugin) handlePreRender(ctx converter.Context, doc *html.Node) {
	for _, node := range dom.FindAllNodes(doc, nameIsImageOrSource) {
		if dom.NodeName(node) == "img" {
			useLazyAttribute(node, "src", p.srcAttributes)
		}
		useLazyAttribute(node, "srcset", defaultSrcsetAttributes)
	}

	// Only the images that still don't have a src need the image from the noscript
	domutils.UseImageSrcset(ctx, doc)
	domutils.UseNoscriptImages(ctx, doc)
}
