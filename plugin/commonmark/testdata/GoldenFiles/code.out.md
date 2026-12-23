<!--------------------------------------
                Basics
--------------------------------------->

<!--different tags-->

`inline code`

`variable`

`sample output`

`keyboard input`

`teletype text`

* * *

<!--code tag inlined in a text-->

When `x = 3`, that means `x + 2 = 5`

A simple equation: `x` = `y` + 2

<!--------------------------------------
                Adjacent
--------------------------------------->

<!--code tags close to each other-->

before `A` middle `B` after

before`A`middle`B`after

<!--code tags next to each other-->

before `A` `B` after

before`AB`after

<!--backticks in the text before the code-->

\`\``code`

\`\`\``code`

\~~~\`code\`

`ABCDE`

<!--------------------------------------
            Other Tags (outside)
--------------------------------------->

before **`inline code`** after

before *`inline code`* after

before**a`inline code`b**after

before**a`inline code`b**after

before **`inline code`** after

before **`inline code`** after

before *`inline code` and `inline code`* after

before *`inline code` and `inline code`* after

* * *

before **`inline code`** after

before *`inline code`* after

before **`inline code`** after

before *`inline code`* after

* * *

before **`<pre>`** after

<!--------------------------------------
            Other Tags (inside)
--------------------------------------->

<!--code tag with other tags inside-->

before `<img>` after

before after

before `A middle B` after

<!--code tag with pre and other tags inside-->

```

The <img> tag is used to embed an image.

The  tag is used to embed an image.
```

<!--list inside code block-->

```

    
        List Item One
        List Item Two
        List Item Three
    
```

<!--multiple code tags inside pre (one per line)-->

```
line one
line two
```

<!--multiple code tags inside pre (newline already in the text)-->

```
line one
line two
```

<!--multiple code tags inside pre (newline between the tags)-->

```
line one
line two
```

<!--div tags inside pre (one per line)-->

```
line one
line two
```

<!--div tag between text inside pre-->

```
line one
line two
line three
```

<!--paragraphs inside pre-->

```
line one
line two
```

<!--------------------------------------
    Whitespace &amp; Special Characters
--------------------------------------->

<!--empty tags-->

An inline code that is empty except spaces:

beforeafter

before after

before after

before` `after

before ` ` after

before ` ` after

before`  `after

before `  ` after

before `  ` after

beforeafter

before after

before after

```

```

```
 
```

```
  
```

```

  
```

```
Beginning of code
 
  
  


End of code
```

```
Start of many newlines






End of many newlines
```

* * *

<!--white spaces at edges-->

`inline code`

`inline code`

`inline code`

`inline code`

`inline code`

* * *

<!--code tag with backtick-->

An inline code that contains backticks:

``with ` backtick``

```with `` backticks```

`````a ``` b ```` c ` d`````

`` `starting & ending with a backtick` ``

* * *

An inline code that just contains backticks:

before``` `` ```after

before``` `` ```after

before``` `` ```after

before ``` `` ``` after

before ``` `` ``` after

before ``` `` ``` after

before ``` `` ``` after

before ``` `` ``` after

before ``` `` ``` after

* * *

<!--with fence characters-->

````
```
````

```
~~~
```

```````

Some ```
totally `````` normal
` code
```````

```

Some ~~~
totally ~~~~~~ normal
~ code
```

<!--------------------------------------
            Combinations
--------------------------------------->

before `just code` after

before

```
just pre
```

after

before

```
code inside pre
```

after

before

```
pre inside code
```

after

* * *

before `// just code // another line` after

before

```
// just pre
// another line
```

after

before

```
// code inside pre
// another line
```

after

before

```

// pre inside code
// another line
```

after

<!--------------------------------------
            Languages
--------------------------------------->

```one
content
```

```two
content
```

<!--------------------------------------
    Languages: Highlighting Libraries
--------------------------------------->

<!--highlight.js-->

```go
return nil
```

<!--prism-->

```go
return nil
```

<!--google code prettify-->

```go
return nil
```

<!--stackoverflow-->

```go
return nil
```

<!--wordpress (gutenberg)-->

```go
return nil
```

<!--docusaurus (prism)-->

```go
return nil
```

<!--hugo (chroma) with data-lang-->

```go
return nil
```

<!--wechat (data-lang)-->

```go
return nil
```

<!--astro (expressive code)-->

```go
return nil
```

<!--rehype-pretty-code-->

```go
return nil
```

<!--vitepress (shiki)-->

go

```go
return nil
```

<!--mkdocs material (pygments)-->

```go
return nil
```

<!--jekyll (kramdown + rouge)-->

```go
return nil
```

<!--github-->

```go
return nil
```

<!--sphinx (pygments)-->

```go
return nil
```

<!--pandoc-->

```go
return nil
```

<!--rustdoc-->

```
return None;
```

<!--mdn (brush)-->

js

```js
return null;
```

<!--NOT a language: "lang-en" is the natural language of the content-->

Run this:

```
return nil
```

<!--NOT a language: the lang attribute is the natural language-->

```
return nil
```

<!--NOT a language: just "highlight"-->

```
return nil
```

<!--------------------------------------
            With Highlighting
--------------------------------------->

```
Line 0
    Line 1 AB C
    Line 2 AB C
Line 3
```

* * *

```

    Line 1 AB C
    Line 2 AB C
```

* * *

```

    Line 1 AB C
    Line 2 AB C

```

<!--------------------------------------
            Line Numbers
     (separate table cell, issue #185)
--------------------------------------->

<!--hexo (highlight.js) with figure-->

```go
func add(a, b int) int {
	return a + b
}
```

<!--hexo (highlight.js) without figure-->

```
int sum(
  _In_ int a,
  _In_ int b
);
```

<!--mkdocs material (pygments)-->

```py
def greet(name):
    message = "Hello " + name
    return message
```

<!--hugo (chroma)-->

```html
<ul>
  <li>Item</li>
</ul>
```

<!--jekyll (kramdown + rouge)-->

```plaintext
first line of plain text
second line of plain text
```

<!--jekyll (highlight tag + rouge)-->

```javascript
const items = [1, 2];
const total = items.length;
console.log(total);
```

<!--line numbers not starting at 1-->

```go
x := 1
y := 2
```

<!--NOT line numbers: numbers are not consecutive-->

```
1
3
```

```
first
second
```

<!--NOT line numbers: first cell contains text-->

```
Step 1
```

```
npm install
```

<!--NOT line numbers: first cell has no pre-->

1

```
npm install
```

<!--NOT line numbers: multiple rows-->

```
1
```

```
npm install
```

```
2
```

```
npm test
```