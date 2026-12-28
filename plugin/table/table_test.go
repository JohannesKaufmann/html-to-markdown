package table

import (
	"bytes"
	"strings"
	"testing"

	"github.com/JohannesKaufmann/dom"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/internal/tester"
	"github.com/JohannesKaufmann/html-to-markdown/v2/marker"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	"golang.org/x/net/html"
)

func TestGoldenFiles(t *testing.T) {
	goldenFileConvert := func(htmlInput []byte) ([]byte, error) {
		conv := converter.NewConverter(
			converter.WithPlugins(
				base.NewBasePlugin(),
				commonmark.NewCommonmarkPlugin(),
				NewTablePlugin(),
			),
		)

		return conv.ConvertReader(bytes.NewReader(htmlInput))
	}

	tester.GoldenFiles(t, goldenFileConvert, goldenFileConvert)
}

func TestOptionFunc_Validation(t *testing.T) {
	testCases := []struct {
		option   option
		expected string
	}{
		{
			option:   WithSpanCellBehavior("random"),
			expected: `error while initializing "table" plugin: unknown value "random" for span cell behavior`,
		},
		{
			option:   WithNewlineBehavior("random"),
			expected: `error while initializing "table" plugin: unknown value "random" for newline behavior`,
		},
		{
			option:   WithCellPaddingBehavior("random"),
			expected: `error while initializing "table" plugin: unknown value "random" for cell padding behavior`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.expected, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.option),
				),
			)

			out, err := conv.ConvertString("<strong>test</strong>")
			if err == nil {
				t.Fatal("expected error")
			}
			if err.Error() != tC.expected {
				t.Errorf("expected %q but got %q", tC.expected, err.Error())
			}
			if out != "" {
				t.Error("expected empty output")
			}
		})
	}
}

func TestOptionFunc_ColRowSpan(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		// - - - - - - - - - - default - - - - - - - - - - //
		{
			desc: "default",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorEmpty),
			},
			input: `
<table>
  <tr>
    <td>A</td>
    <td colspan="3">B</td>
  </tr>
  <tr>
    <td>1</td>
    <td>2</td>
    <td>3</td>
    <td>4</td>
  </tr>
</table>
			`,
			expected: `
|   |   |   |   |
|---|---|---|---|
| A | B |   |   |
| 1 | 2 | 3 | 4 |
			`,
		},

		// - - - - - - - - - - colspan - - - - - - - - - - //
		{
			desc: "colspan=3",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
  <tr>
    <td>A</td>
    <td colspan="3">B</td>
  </tr>
  <tr>
    <td>1</td>
    <td>2</td>
    <td>3</td>
    <td>4</td>
  </tr>
</table>
			`,
			expected: `
|   |   |   |   |
|---|---|---|---|
| A | B | B | B |
| 1 | 2 | 3 | 4 |
			`,
		},
		// - - - - - - - - - - rowspan - - - - - - - - - - //
		{
			desc: "rowspan=3",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
	<tr>
		<td>A</td>
		<td rowspan="3">B</td>
	</tr>
	<tr></tr>
	<tr></tr>
</table>
			`,
			expected: `
|   |   |
|---|---|
| A | B |
|   | B |
|   | B |
			`,
		},

		// - - - - - - - - - - colspan & rowspan - - - - - - - - - - //
		{
			desc: "cell with colspan and rowspan",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
	<tr>
		<td>A</td>
		<td colspan="3" rowspan="3">B</td>
		<td>C</td>
	</tr>
	<tr></tr>
	<tr></tr>
</table>
			`,
			expected: `
|   |   |   |
|---|---|---|
| A | B | C |
|   | B |   |
|   | B |   |
			`,
		},
		{
			desc: "shifting content",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
	<tr>
		<td>A</td>
		<td colspan="3" rowspan="3">B</td>
		<td>C</td>
	</tr>
	<tr>
		<td>1</td>
		<td>2</td>
		<td>3</td>
	</tr>
	<tr></tr>
</table>
			`,
			expected: `
|   |   |   |   |
|---|---|---|---|
| A | B | C |   |
| 1 | B | 2 | 3 |
|   | B |   |   |
			`,
		},
		{
			desc: "larger than the table",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
	<tr>
		<td rowspan="10">A</td>
		<td>B</td>
		<td colspan="10">C</td>
	</tr>
	<tr>
		<td>D</td>
	</tr>
</table>
			`,
			expected: `
|   |   |   |
|---|---|---|
| A | B | C |
| A | D |   |
			`,
		},
		{
			desc: "rowspans overlap with colspans",
			options: []option{
				WithSpanCellBehavior(SpanBehaviorMirror),
			},
			input: `
<table>
	<tr>
		<td rowspan="3">A</td>
		<td colspan="2">B</td>
		<td>C</td>
	</tr>
	<tr>
		<td rowspan="2" colspan="2">D</td>
		<td>E</td>
	</tr>
	<tr>
		<td>F</td>
	</tr>
</table>
			`,
			expected: `
|   |   |   |
|---|---|---|
| A | B | C |
| A | D | E |
| A | D | F |
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

func TestOptionFunc_ColRowSpan_Mirror(t *testing.T) {
	// "Math" already covers a spot of the second row, so it stays there.
	input := `
<table>
  <tr>
    <th>Monday</th>
    <th rowspan="2" align="center">Math</th>
    <th>English</th>
  </tr>
  <tr>
    <td colspan="2">Tuesday</td>
    <td>Sports</td>
  </tr>
</table>
	`
	expected := `
| Monday  | Math | English |
|---------|:----:|---------|
| Tuesday | Math | Sports  |
	`

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			NewTablePlugin(WithSpanCellBehavior(SpanBehaviorMirror)),
		),
	)
	output, err := conv.ConvertString(input)
	if err != nil {
		t.Fatal(err)
	}
	if actual := strings.TrimSpace(output); actual != strings.TrimSpace(expected) {
		t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
	}
}

func TestTableTooLarge(t *testing.T) {
	input := "<p>before</p><table><tr><td>Berlin</td>" +
		strings.Repeat("<td></td>", 2_000) + "</tr>" +
		strings.Repeat("<tr></tr>", 2_000) + "</table><p>after</p>"

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			NewTablePlugin(),
		),
	)
	output, err := conv.ConvertString(input)
	if err != nil {
		t.Fatal(err)
	}

	// The table is skipped, but the content is still there.
	expected := "before\n\nBerlin\n\nafter"
	if output != expected {
		t.Errorf("expected %q but got %q", expected, output)
	}
}

// A table that was not created by the parser can have rows without a <tbody>.
func TestConvertNode_WithoutTbody(t *testing.T) {
	newNode := func(name string, children ...*html.Node) *html.Node {
		node := &html.Node{Type: html.ElementNode, Data: name}
		for _, child := range children {
			node.AppendChild(child)
		}
		return node
	}
	newText := func(content string) *html.Node {
		return &html.Node{Type: html.TextNode, Data: content}
	}

	table := newNode("table",
		newNode("tr", newNode("th", newText("Name")), newNode("th", newText("City"))),
		newNode("tr", newNode("td", newText("Anna")), newNode("td", newText("Berlin"))),
	)

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
			NewTablePlugin(),
		),
	)
	output, err := conv.ConvertNode(table)
	if err != nil {
		t.Fatal(err)
	}

	expected := "| Name | City   |\n|------|--------|\n| Anna | Berlin |"
	if actual := strings.TrimSpace(string(output)); actual != expected {
		t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
	}
}

func TestMissingCells(t *testing.T) {
	const input = `
<table>
	<tr><th>A</th></tr>
	<tr><td>1</td><td>2</td><td>long</td></tr>
	<tr></tr>
	<tr><td>1</td><td></td></tr>
</table>
	`

	testCases := []struct {
		padding  CellPaddingBehavior
		expected string
	}{
		{
			padding: CellPaddingBehaviorAligned,
			expected: `
| A |   |      |
|---|---|------|
| 1 | 2 | long |
|   |   |      |
| 1 |   |      |
			`,
		},
		{
			padding: CellPaddingBehaviorMinimal,
			expected: `
| A |  |  |
|---|---|---|
| 1 | 2 | long |
|  |  |  |
| 1 |  |  |
			`,
		},
		{
			padding: CellPaddingBehaviorNone,
			expected: `
|A|||
|---|---|---|
|1|2|long|
||||
|1|||
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(string(tC.padding), func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(WithCellPaddingBehavior(tC.padding)),
				),
			)

			output, err := conv.ConvertString(input)
			if err != nil {
				t.Fatal(err)
			}

			expected := strings.TrimSpace(tC.expected)
			if output != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, output)
			}
		})
	}
}

func TestOptionFunc_EmptyRows(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		// - - - - - - - - - - default - - - - - - - - - - //
		{
			desc:    "by default keep empty rows",
			options: []option{},
			input: `
<table>
  <tr>
    <td></td>
    <td>B1</td>
  </tr>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td>A3</td>
    <td></td>
  </tr>
</table>
			`,
			expected: `
|    |    |
|----|----|
|    | B1 |
|    |    |
| A3 |    |
			`,
		},
		{
			desc: "some rows are empty",
			options: []option{
				WithSkipEmptyRows(true),
			},
			input: `
<table>
  <tr>
    <td></td>
    <td>B1</td>
  </tr>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td>A3</td>
    <td></td>
  </tr>
  <tr>
    <td>    </td>
    <td>    </td>
  </tr>
</table>
			`,
			expected: `
|    |    |
|----|----|
|    | B1 |
| A3 |    |
			`,
		},
		{
			desc: "the empty row has more cells",
			options: []option{
				WithSkipEmptyRows(true),
			},
			input: `
<table>
  <tr>
    <th>Name</th>
    <th>City</th>
  </tr>
  <tr>
    <td></td>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td>Anna</td>
    <td>Berlin</td>
  </tr>
</table>
			`,
			expected: `
| Name | City   |
|------|--------|
| Anna | Berlin |
			`,
		},
		{
			desc: "all rows are empty",
			options: []option{
				WithSkipEmptyRows(true),
			},
			input: `
<p>Before</p>

<table>
  <caption>A description</caption>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td></td>
    <td></td>
  </tr>
</table>

<p>After</p>
			`,
			expected: `
Before

A description

After
			`,
		},
		{
			desc: "element that is not rendered",
			options: []option{
				WithSkipEmptyRows(true),
			},
			input: `
<p>Before</p>

<table>
  <tr>
    <td>
      <script type="text/javascript" src="/script"></script>
    </td>
  </tr>
</table>

<p>After</p>
			`,
			expected: `
Before

After
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

func TestOptionFunc_PromoteHeader(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		// - - - - - - - - - - default - - - - - - - - - - //
		{
			desc:    "default",
			options: []option{},
			input: `
<table>
  <tr>
    <td>A1</td>
    <td>B1</td>
  </tr>
  <tr>
    <td>A2</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
|    |    |
|----|----|
| A1 | B1 |
| A2 | B2 |
			`,
		},
		{
			desc: "not needed",
			options: []option{
				WithHeaderPromotion(true),
			},
			input: `
<table>
  <tr>
    <th>Heading</th>
    <th>Heading</th>
  </tr>
  <tr>
    <td>A1</td>
    <td>B1</td>
  </tr>
  <tr>
    <td>A2</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
| Heading | Heading |
|---------|---------|
| A1      | B1      |
| A2      | B2      |
			`,
		},

		{
			desc: "promote first row",
			options: []option{
				WithHeaderPromotion(true),
			},
			input: `
<table>
  <tr>
    <td>A1</td>
    <td>B1</td>
  </tr>
  <tr>
    <td>A2</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
| A1 | B1 |
|----|----|
| A2 | B2 |
			`,
		},
		{
			desc: "promote first row (but it is empty)",
			options: []option{
				WithHeaderPromotion(true),
			},
			input: `
<table>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td>A1</td>
    <td>B1</td>
  </tr>
  <tr>
    <td>A2</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
|    |    |
|----|----|
| A1 | B1 |
| A2 | B2 |
			`,
		},
		{
			desc: "deleted empty rows & promoted first row",
			options: []option{
				WithHeaderPromotion(true),
				WithSkipEmptyRows(true),
			},
			input: `
<table>
  <tr>
    <td></td>
    <td></td>
  </tr>
  <tr>
    <td>A1</td>
    <td>B1</td>
  </tr>
  <tr>
    <td>A2</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
| A1 | B1 |
|----|----|
| A2 | B2 |
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

func TestOptionFunc_PresentationTable(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		{
			desc:    "default",
			options: []option{},
			input: `
<table role="presentation">
  <tr>
    <td>A1</td>
    <td>A2</td>
  </tr>
  <tr>
    <td>B1</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
A1 A2 

B1 B2
			`,
		},
		{
			desc: "keep the presentation table",
			options: []option{
				WithPresentationTables(true),
			},
			input: `
<table role="presentation">
  <tr>
    <td>A1</td>
    <td>A2</td>
  </tr>
  <tr>
    <td>B1</td>
    <td>B2</td>
  </tr>
</table>
			`,
			expected: `
|    |    |
|----|----|
| A1 | A2 |
| B1 | B2 |
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

func TestOptionFunc_NewlineBehavior(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		{
			desc: "with skip behavior (default)",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorSkip),
			},
			input: `
<table>
	<tr>
		<td>A11<br />A12</td>
	</tr>
</table>
			`,
			expected: `
A11  
A12
			`,
		},
		{
			desc: "with preserve behavior",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>A11<br>A12</td>
    <td>B11<br />B12</td>
  </tr>
</table>
			`,
			expected: `
|              |              |
|--------------|--------------|
| A11<br />A12 | B11<br />B12 |
`,
		},
		{
			desc: "with preserve behavior and spaces around br",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>--verbose</td>
    <td>Print more output. <br> Useful for debugging.</td>
  </tr>
</table>
			`,
			expected: `
|           |                                               |
|-----------|-----------------------------------------------|
| --verbose | Print more output.<br />Useful for debugging. |
			`,
		},
		{
			desc: "with preserve behavior and multiple br",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>--config</td>
    <td>Path to the config file.<br><br>Defaults to ./app.yaml</td>
  </tr>
</table>
			`,
			expected: `
|          |                                                            |
|----------|------------------------------------------------------------|
| --config | Path to the config file.<br /><br />Defaults to ./app.yaml |
			`,
		},
		{
			desc: "with preserve behavior and br between inline elements",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td><strong>Required</strong><br><em>since v2</em></td>
    <td>See the <a href="/docs/auth">auth docs</a>.<br><em>Optional</em> for local use.</td>
  </tr>
</table>
			`,
			expected: `
|                              |                                                                 |
|------------------------------|-----------------------------------------------------------------|
| **Required**<br />*since v2* | See the [auth docs](/docs/auth).<br />*Optional* for local use. |
			`,
		},
		{
			desc: "with preserve behavior and br at the start and end",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td><br>--quiet<br></td>
    <td><br>Print nothing.</td>
  </tr>
</table>
			`,
			expected: `
|         |                |
|---------|----------------|
| --quiet | Print nothing. |
			`,
		},
		{
			desc: "with preserve behavior and paragraphs",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>access_token</td>
    <td><p>The token for the request.</p><p>It expires after one hour.</p></td>
  </tr>
</table>
			`,
			expected: `
|              |                                                                  |
|--------------|------------------------------------------------------------------|
| access_token | The token for the request.<br /><br />It expires after one hour. |
			`,
		},
		{
			desc: "with preserve behavior and divs",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>Opening hours</td>
    <td><div>Monday to Friday</div><div>9:00 to 17:00</div></td>
  </tr>
</table>
			`,
			expected: `
|               |                                           |
|---------------|-------------------------------------------|
| Opening hours | Monday to Friday<br /><br />9:00 to 17:00 |
			`,
		},
		{
			desc: "with preserve behavior and br before a paragraph",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>--out</td>
    <td>Deprecated.<br><p>Use --output instead.</p></td>
  </tr>
</table>
			`,
			expected: `
|       |                                              |
|-------|----------------------------------------------|
| --out | Deprecated.<br /><br />Use --output instead. |
			`,
		},
		{
			desc: "with preserve behavior and three br",
			options: []option{
				WithNewlineBehavior(NewlineBehaviorPreserve),
			},
			input: `
<table>
  <tr>
    <td>Address</td>
    <td>Main Street 1<br><br><br>12345 Springfield</td>
  </tr>
</table>
			`,
			expected: `
|         |                                            |
|---------|--------------------------------------------|
| Address | Main Street 1<br /><br />12345 Springfield |
			`,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}

			// The markdown must also be recognized as the same table by a GFM parser.
			assertTableWithGFM(t, tC.input, output)
		})
	}
}

// A custom renderer (e.g. from another plugin) can write a code block
// with the code block newline marker. That marker is only replaced
// with a real newline at the very end, so the table plugin cannot see it
// as a newline. The table must not be broken by it.
func TestOptionFunc_NewlineBehavior_CodeBlockMarker(t *testing.T) {
	const input = `
<table>
  <tr>
    <td>Install</td>
    <td><code-sample>npm install</code-sample></td>
  </tr>
</table>
`
	testCases := []struct {
		desc     string
		behavior NewlineBehavior
		expected string
	}{
		{
			desc:     "with skip behavior",
			behavior: NewlineBehaviorSkip,
			expected: `
Install

~~~
npm install
~~~
			`,
		},
		{
			desc:     "with preserve behavior",
			behavior: NewlineBehaviorPreserve,
			expected: `
Install

~~~
npm install
~~~
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(
						WithNewlineBehavior(tC.behavior),
					),
				),
			)
			conv.Register.RendererFor("code-sample", converter.TagTypeBlock, func(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
				w.WriteString("\n\n~~~")
				w.Write(marker.BytesMarkerCodeBlockNewline)
				w.WriteString(dom.CollectText(n))
				w.Write(marker.BytesMarkerCodeBlockNewline)
				w.WriteString("~~~\n\n")
				return converter.RenderSuccess
			}, converter.PriorityStandard)

			output, err := conv.ConvertString(input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}

			// The markdown must also be recognized as the same table by a GFM parser.
			assertTableWithGFM(t, input, output)
		})
	}
}

// Block content (e.g. lists or code blocks) inside of table cells,
// with the "html" newline behavior.
//
// Note: The "~~~" fence is used so that the expected output
// can be written with raw strings (which cannot contain backticks).
func TestOptionFunc_NewlineBehavior_Blocks(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc: "a list",
			input: `
<table>
  <tr>
    <td>Features</td>
    <td><ul><li>Fast</li><li><strong>Free</strong> and <a href="/license">open source</a></li></ul></td>
  </tr>
</table>
			`,
			expected: `
|          |                                                                     |
|----------|---------------------------------------------------------------------|
| Features | <ul><li>Fast</li><li>**Free** and [open source](/license)</li></ul> |
			`,
		},
		{
			desc: "text before a list",
			input: `
<table>
  <tr>
    <td>Formats</td>
    <td>Supported formats:<ul><li>PNG</li><li>JPEG</li></ul></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                      |
|---------|------------------------------------------------------|
| Formats | Supported formats:<ul><li>PNG</li><li>JPEG</li></ul> |
			`,
		},
		{
			desc: "an ordered list with start",
			input: `
<table>
  <tr>
    <td>Release</td>
    <td><ol start="3"><li>Run the tests</li><li>Tag the version</li></ol></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                                   |
|---------|-------------------------------------------------------------------|
| Release | <ol start="3"><li>Run the tests</li><li>Tag the version</li></ol> |
			`,
		},
		{
			desc: "a nested list",
			input: `
<table>
  <tr>
    <td>Platforms</td>
    <td><ul><li>Desktop<ul><li>Windows</li><li>macOS</li></ul></li><li>Mobile</li></ul></td>
  </tr>
</table>
			`,
			expected: `
|           |                                                                                 |
|-----------|---------------------------------------------------------------------------------|
| Platforms | <ul><li>Desktop<ul><li>Windows</li><li>macOS</li></ul></li><li>Mobile</li></ul> |
			`,
		},
		{
			desc: "paragraphs inside a list item",
			input: `
<table>
  <tr>
    <td>Steps</td>
    <td><ul><li><p>Download the file.</p><p>Check the checksum.</p></li></ul></td>
  </tr>
</table>
			`,
			expected: `
|       |                                                                     |
|-------|---------------------------------------------------------------------|
| Steps | <ul><li>Download the file.<br /><br />Check the checksum.</li></ul> |
			`,
		},
		{
			desc: "a pipe inside a list",
			input: `
<table>
  <tr>
    <td>Operators</td>
    <td><ul><li>a | b</li><li>a || b</li></ul></td>
  </tr>
</table>
			`,
			expected: `
|           |                                           |
|-----------|-------------------------------------------|
| Operators | <ul><li>a \| b</li><li>a \|\| b</li></ul> |
			`,
		},
		{
			desc: "a blockquote",
			input: `
<table>
  <tr>
    <td>Warning</td>
    <td><blockquote>Do not use this in <em>production</em>.</blockquote></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                           |
|---------|-----------------------------------------------------------|
| Warning | <blockquote>Do not use this in *production*.</blockquote> |
			`,
		},
		{
			desc: "a heading",
			input: `
<table>
  <tr>
    <td>v1</td>
    <td><h3>Deprecated</h3>Use <a href="/v2">v2</a> instead.</td>
  </tr>
</table>
			`,
			expected: `
|    |                                           |
|----|-------------------------------------------|
| v1 | <h3>Deprecated</h3>Use [v2](/v2) instead. |
			`,
		},
		{
			desc: "a horizontal rule",
			input: `
<table>
  <tr>
    <td>Notes</td>
    <td>Before the update<hr>After the update</td>
  </tr>
</table>
			`,
			expected: `
|       |                                         |
|-------|-----------------------------------------|
| Notes | Before the update<hr />After the update |
			`,
		},
		{
			desc: "a code block",
			input: `
<table>
  <tr>
    <td>Go</td>
    <td><pre><code class="language-go">if a &lt; b || *c {
	return [x](y)
}</code></pre></td>
  </tr>
</table>
			`,
			expected: `
|    |                                                                                               |
|----|-----------------------------------------------------------------------------------------------|
| Go | <pre><code class="language-go">if a &lt; b \|\| \*c {<br />	return \[x](y)<br />}</code></pre> |
			`,
		},
		{
			desc: "a code block with br",
			input: `
<table>
  <tr>
    <td>Install</td>
    <td><pre>npm install<br>npm test</pre></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                   |
|---------|---------------------------------------------------|
| Install | <pre><code>npm install<br />npm test</code></pre> |
			`,
		},
		{
			desc: "a code block with one code tag per line",
			input: `
<table>
  <tr>
    <td>Install</td>
    <td><pre><code>npm install</code><code>npm test</code></pre></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                   |
|---------|---------------------------------------------------|
| Install | <pre><code>npm install<br />npm test</code></pre> |
			`,
		},
		{
			desc: "a code block with one div per line",
			input: `
<table>
  <tr>
    <td>Install</td>
    <td><pre><div>npm install</div><div>npm test</div></pre></td>
  </tr>
</table>
			`,
			expected: `
|         |                                                   |
|---------|---------------------------------------------------|
| Install | <pre><code>npm install<br />npm test</code></pre> |
			`,
		},
		{
			desc: "a nested table with caption",
			input: `
<table>
  <tr>
    <td>Phone</td>
    <td>
      <table>
        <caption>Specs</caption>
        <tr><th>Weight</th><td>180 g</td></tr>
      </table>
    </td>
  </tr>
</table>
			`,
			expected: `
|       |                                                                                               |
|-------|-----------------------------------------------------------------------------------------------|
| Phone | <table><caption>Specs</caption> <tbody><tr><th>Weight</th><td>180 g</td></tr></tbody></table> |
			`,
		},
		{
			desc: "a nested table",
			input: `
<table>
  <tr>
    <td>Laptop</td>
    <td>
      <table>
        <tr><th>Weight</th><td>1.2 kg</td></tr>
        <tr><th>Battery</th><td>12 hours</td></tr>
      </table>
    </td>
  </tr>
</table>
			`,
			expected: `
|        |                                                                                                                  |
|--------|------------------------------------------------------------------------------------------------------------------|
| Laptop | <table><tbody><tr><th>Weight</th><td>1.2 kg</td></tr> <tr><th>Battery</th><td>12 hours</td></tr></tbody></table> |
			`,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(
						commonmark.WithCodeBlockFence("~~~"),
					),
					NewTablePlugin(
						WithNewlineBehavior(NewlineBehaviorHTML),
					),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}

			// The markdown must also be recognized as the same table by a GFM parser.
			assertTableWithGFM(t, tC.input, output)
		})
	}
}

// A custom renderer for table cells (e.g. from another plugin) must still be used.
func TestCustomCellRenderer(t *testing.T) {
	const input = `
<table>
  <tr>
    <th>User</th>
    <th>Password</th>
  </tr>
  <tr>
    <td>admin</td>
    <td class="redact">hunter2</td>
  </tr>
</table>
`
	testCases := []struct {
		desc     string
		behavior NewlineBehavior
		expected string
	}{
		{
			desc:     "with skip behavior",
			behavior: NewlineBehaviorSkip,
			expected: `
| User  | Password |
|-------|----------|
| admin | hunter2  |
			`,
		},
		{
			desc:     "with html behavior",
			behavior: NewlineBehaviorHTML,
			expected: `
| User  | Password |
|-------|----------|
| admin | hunter2  |
			`,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(
						WithNewlineBehavior(tC.behavior),
					),
				),
			)
			conv.Register.RendererFor("td", converter.TagTypeBlock, func(ctx converter.Context, w converter.Writer, n *html.Node) converter.RenderStatus {
				if !dom.HasClass(n, "redact") {
					return converter.RenderTryNext
				}
				w.WriteString("[redacted]")
				return converter.RenderSuccess
			}, converter.PriorityEarly)

			output, err := conv.ConvertString(input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

// Code blocks inside of table cells, with the "preserve" newline behavior.
//
// Note: The "~~~" fence is used so that the expected output
// can be written with raw strings (which cannot contain backticks).
func TestOptionFunc_NewlineBehavior_CodeBlocks(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		expected string
	}{
		{
			desc: "a single-line code block",
			input: `
<table>
  <tr>
    <td>install</td>
    <td><pre>npm install</pre></td>
  </tr>
</table>
			`,
			expected: `
install

~~~
npm install
~~~
			`,
		},
		{
			desc: "a multi-line code block",
			input: `
<table>
  <tr>
    <td>test</td>
    <td><pre>npm install
npm test</pre></td>
  </tr>
</table>
			`,
			expected: `
test

~~~
npm install
npm test
~~~
			`,
		},
		{
			desc: "br inside a code block",
			input: `
<table>
  <tr>
    <td>test</td>
    <td><pre>npm install<br>npm test</pre></td>
  </tr>
</table>
			`,
			expected: `
test

~~~
npm install
npm test
~~~
			`,
		},
		{
			desc: "a code block with language, empty line and indentation",
			input: `
<table>
  <tr>
    <td>Go</td>
    <td><pre><code class="language-go">func main() {
	fmt.Println("hi")

	os.Exit(0)
}</code></pre></td>
  </tr>
</table>
			`,
			expected: `
Go

~~~go
func main() {
	fmt.Println("hi")

	os.Exit(0)
}
~~~
			`,
		},
		{
			desc: "text before a code block",
			input: `
<table>
  <tr>
    <td>build</td>
    <td>Run this:<pre>make build
make test</pre></td>
  </tr>
</table>
			`,
			expected: `
build Run this:

~~~
make build
make test
~~~
			`,
		},
		{
			desc: "a pipe inside a code block",
			input: `
<table>
  <tr>
    <td>bash</td>
    <td><pre>cat file.txt | grep error
echo done</pre></td>
  </tr>
</table>
			`,
			expected: `
bash

~~~
cat file.txt | grep error
echo done
~~~
			`,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(
						commonmark.WithCodeBlockFence("~~~"),
					),
					NewTablePlugin(
						WithNewlineBehavior(NewlineBehaviorPreserve),
					),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}

			// The markdown must also be recognized as the same table by a GFM parser.
			assertTableWithGFM(t, tC.input, output)
		})
	}
}

func TestOptionFunc_CellPaddingBehavior(t *testing.T) {
	testCases := []struct {
		desc     string
		input    string
		options  []option
		expected string
	}{
		{
			desc:    "with padding behavior (default)",
			options: []option{},
			input: `
<table>
  <tr>
    <td>This line has some way longer text than the other line below it.</td>
    <td>A2</td>
  </tr>
  <tr>
    <td>B1</td>
    <td>This one has longer text than the line above.</td>
  </tr>
</table>
			`,
			expected: `
|                                                                  |                                               |
|------------------------------------------------------------------|-----------------------------------------------|
| This line has some way longer text than the other line below it. | A2                                            |
| B1                                                               | This one has longer text than the line above. |
			`,
		},
		{
			desc: "with minimal padding behavior",
			options: []option{
				WithCellPaddingBehavior(CellPaddingBehaviorMinimal),
			},
			input: `
<table>
  <tr>
    <td>This line has some way longer text than the other line below it.</td>
    <td>A2</td>
  </tr>
  <tr>
    <td>B1</td>
    <td>This one has longer text than the line above.</td>
  </tr>
</table>
			`,
			expected: `
|  |  |
|---|---|
| This line has some way longer text than the other line below it. | A2 |
| B1 | This one has longer text than the line above. |
`,
		},
		{
			desc: "without padding behavior",
			options: []option{
				WithCellPaddingBehavior(CellPaddingBehaviorNone),
			},
			input: `
<table>
  <tr>
    <td>This line has some way longer text than the other line below it.</td>
    <td>A2</td>
  </tr>
  <tr>
    <td>B1</td>
    <td>This one has longer text than the line above.</td>
  </tr>
</table>
			`,
			expected: `
|||
|---|---|
|This line has some way longer text than the other line below it.|A2|
|B1|This one has longer text than the line above.|
`,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			conv := converter.NewConverter(
				converter.WithPlugins(
					base.NewBasePlugin(),
					commonmark.NewCommonmarkPlugin(),
					NewTablePlugin(tC.options...),
				),
			)

			output, err := conv.ConvertString(tC.input)
			if err != nil {
				t.Error(err)
			}

			actual := strings.TrimSpace(output)
			expected := strings.TrimSpace(tC.expected)

			if actual != expected {
				t.Errorf("expected\n%s\nbut got\n%s\n", expected, actual)
			}
		})
	}
}

// If the table cannot be converted, the cells are rendered a second time.
func TestLinkStyleReferenced_SkippedTable(t *testing.T) {
	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(
				commonmark.WithLinkStyle(commonmark.LinkStyleReferencedIndex),
			),
			NewTablePlugin(),
		),
	)

	input := `
<p><a href="/flour">Flour</a></p>
<table>
  <tr>
    <td><a href="/water">Water</a></td>
    <td>cold<br />or warm</td>
  </tr>
</table>
<p><a href="/salt">Salt</a></p>
	`
	expected := "[Flour][1]\n\n[Water][2] cold  \nor warm\n\n[Salt][3]\n\n[1]: /flour\n[2]: /water\n[3]: /salt"

	output, err := conv.ConvertString(input)
	if err != nil {
		t.Fatal(err)
	}
	if output != expected {
		t.Errorf("expected %q but got %q", expected, output)
	}
}
