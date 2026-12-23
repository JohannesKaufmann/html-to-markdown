<!--------------------------------------
                Basics
--------------------------------------->

<!--no src attributes-->

<!--basics-->

![](/relative_url)

![](www.example.com/absolute_url)

<!--other attributes-->

![alt text](/url)

![](/url "title text")

![alt text](/url "title text")

<!--------------------------------------
            Special Characters
--------------------------------------->

![  the  alt  attribute  ](/url)

![the alt "attribute"](/url)

![the alt 'attribute'](/url)

![the alt attribute](/url)

![the \[alt\] attribute](/url)

![the (alt) attribute](/url)

![the \](alt) attribute](/url)

* * *

![](/url "  the  title  attribute  ")

![](/url 'the title "attribute"')

![](/url "the title 'attribute'")

![](/url "the title attribute")

![](/url "the [title] attribute")

![](/url "the (title) attribute")

![](/url "the )(title) attribute")

* * *

<!--backslashes in the title-->

![](/url "C:\Windows\\")

![](/url "C:\Users\\_shared")

<!--backslashes in the alt-->

![C:\Windows\\](/url)

![C:\Windows\System32](/url)

![C:\Users\\\_shared](/url)

![\\\server\share](/url)

<!--windows newlines-->

![First line  Second line](/url)

![](/url "First line  Second line")

![the regex \\\[a-z\\\]](/url)

![the regex \\\\\[a-z\]](/url)

<!--html characters in the alt-->

![Use &amp;lt; here](/url)

![Fish & Chips](/url)

![the &lt;video> tag](/url)

<!--formatting in the alt-->

![\*new* and \*\*sale\*\*](/url)

![\_new_ and \_\_sale\_\_](/url)

![the \`map\` function](/url)

**![Price\* incl. VAT](/url)**

<!--no escaping needed in the alt-->

![IMG_2024_01.jpg](/url)

![2 * 3 = 6](/url)

![# 1. - + > ~](/url)

<!--backslashes in the src-->

![](c:%5CUsers%5C_shared%5Cimage.png)

![](c:%5CUsers%5C)

<!--------------------------------------
                Weird URLs
--------------------------------------->

<!--image with data uri-->

![](data:image/gif;base64,abcdefghij)

![](data:image/svg+xml;utf8,%3Csvg%20xmlns='http://www.w3.org/2000/svg'%20width='1080'%20height='956'%3E%3C/svg%3E)

<!--------------------------------------
                Srcset
--------------------------------------->

<!--only srcset: the largest width-->

![Cat](/cat-1200.jpg)

![Cat](/cat-800.jpg "Our cat")

<!--only srcset: the largest density-->

![Logo](/logo@2x.png)

<!--only srcset: commas in the url-->

![Cat](/w_600,h_400/cat.jpg)

<!--the src is just an inline placeholder-->

![Cat](/cat-800.jpg)

<!--a normal src is kept-->

![Cat](/cat.jpg)

<!--next to text and inside a link-->

Our **cat** [![Cat](/cat@2x.jpg)](/cats)is sleeping

<!--------------------------------------
            Combinations
--------------------------------------->

<!-- link with just image -->

[*![Such Icon](/search.svg)*]() [*![Email Icon](/email.svg)*]()

[*![Such Icon](/search.svg)*]() [*![Email Icon](/email.svg)*]()

* * *

<!--image inside a link-->

[![image alt text](/image.jpg "image title text")](/page.html "link title text")

<!--image inside an empty link-->

[![image alt text](/src)]()

<!--------------------------------------
            Picture / Figure
--------------------------------------->

<!--no src: the largest image of the sources-->

<!--no src: the first source if they are the same size-->

![Cat](data:image/gif;base64,abcdefghij "Our cat") 

<!--no src: the srcset of the image is used first-->

![Cat](/cat-800.jpg) 

<!--a normal src is kept-->

![alt text](/image.jpg "title text")

* * *

![alt text](/image.jpg "title text")

caption text