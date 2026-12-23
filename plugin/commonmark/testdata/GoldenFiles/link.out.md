<!--------------------------------------
                Basics
--------------------------------------->

<!--no href attributes-->

[no href]()

[no href]()

[no href]()

* * *

<!--no content-->

[](/no_content)

[](/no_content)

[](/no_content)

[](/no_content)

[](/no_content)

<!--no content but title-->

[](/no_content "link title")

* * *

[relative link](/page.html)

[absolute link](http://simple.org/)

[query params](/page?b=1&a=2)

[fragment heading](#heading)

[fragment](#)

Wir freuen uns über eine [Mail](mailto:hi@example.com?body=Hello%0AJohannes)!

<!--link with broken href-->

[broken link](/page)

[broken link](/page%0A%0A.html)

[with whitespace around](example.com)

[with space inside](http://Open%20Demo)

<!--------------------------------------
            Attributes
--------------------------------------->

<!--link with title-->

[content](/ "link title")

[content](/ "  link title  ")

<!--link with multiline title-->

[content](/ " link  title ")

[content](/ '"link title"')

[content](/ "'link title'")

[content](/ '"link title"')

<!--link with backslashes in the title-->

[backslash at the end](/ "C:\Windows\\")

[backslash before a letter](/ "C:\Windows\System32")

[backslash before punctuation](/ "C:\Users\\_shared")

<!--link with html characters in the title-->

[character entity](/ "Use &amp;lt; here")

[ampersand](/ "Fish & Chips")

[tag](/ "the &lt;video> tag")

[two backslashes](/ "\\\server\share")

[backslash before double quotes](/ 'print(\\"hello\\")')

[backslash before both quotes](/ "it's print(\\\"hello\\\")")

<!--link with backslashes in the href-->

[relative](/docs%5C_shared%5C)

[windows path](c:%5CUsers%5C_shared%5Cfile.pdf)

[windows path with backslash at the end](c:%5CUsers%5C)

<!--link with windows newlines-->

[newline in the href](mailto:hi@example.com?body=Hello%0D%0AJohannes)

[newlines in the title](/ "First line  Second line")

<!--link with the search icon of "Font Awesome"-->

Use the [** Search](/search " Search") to find it

<!--------------------------------------
            Escaping
--------------------------------------->

<!--list with link-->

- [a(b)\[c\]](/page.html)
  
  [a\]](/page.html)

<!--TODO: list with paragraph-->

<!--link-->

[a(b)\[c\]](/page.html)

[a\]](/page.html)

<!--paragraph-->

a(b)\[c]

\[a]

\[a

a]

(a)

(a

a)

<!--split over multiple lines-->

\[a  
b](/c)

!\[a  
b](/c)

\[Note  
1]: /url

<!--no closing bracket-->

the range \[0, 1)

<!--------------------------------------
            Adjacent
--------------------------------------->

[A](/)[B](/)

[A](/) [B](/)

before[A](/)middle[B](/)after

before [A](/) middle [B](/) after

before [A](/) middle [B](/) after

<!--------------------------------------
        Anchor Links in Headings
--------------------------------------->

# [Introduction](#intro)

# [](#intro)Introduction

# Introduction [#](#intro)

# [🔗](#intro) Introduction

<!--------------------------------------
        Content and Combinations
--------------------------------------->

<!--link with space-->

before [content](/) after

before [content](/) after

before [content](/) after

* * *

<!--link with inline styles-->

[**bold** and *italic* text](/)

**bold [and *italic*](/) text**

<!--link with one br-->

[A  
B](/) 

<!--link with two br-->

[A  
\
B](/) 

<!--link with three br-->

[A  
\
B](/)

<!--link with multiple div-->

[A  
\
B  
\
C](/)

<!--multiline link with too many newlines-->

[Start Line  
\
End Line](/)

<!--newlines inside link-->

[newlines around the link content](/)

<!--multiline link inside a list item-->

- [first text  
  \
  second text](/)

<!--link with image-->

[![](/image.jpg)](/page.html)

<!--multiline link-->

[first text  
\
![](/image.jpg)  
\
second text](/page.html)

<!--link with headings-->

[**Heading A**  
**Heading B**](/page.html)

<!--link with an svg-->

[](/ "title")

<!-- link and strong inside word -->

before [**a inside strong**](/) after

before[**a inside strong**](/)after

before [**strong inside a**](/) after

before[**strong inside a**](/)after

before [**middle**](/) after

before [**middle**](/) after

before[**middle**](/)after

before [**middle**](/) after

before [**middle**](/) after

before [**middle**](/) after

before **[with empty span](/)** after

before **[with empty span](/)** after

before **[with empty span](/)** after

* * *

before **[a](/) b**after

before **[a](/)b**after

before **[a](/) b [c](/)** after

* * *

before[*a inside italic*](/)after

before[*italic inside a*](/)after

before[**a inside b**](/)after

before[**b inside a**](/)after

before[**already bold**](/)after

* * *

before **[middle](/)** after

before **[*inside bold & italic*](/)** after

before ***[inside bold & italic](/)a*b**after

before **[inside bold & italic](/)** after

before**a*b[c](/)d*e**after

* * *

before***italic*[link](/)strong**after

<!--------------------------------------
                Nesting
--------------------------------------->

[before  
\
another link  
\
after](/a)