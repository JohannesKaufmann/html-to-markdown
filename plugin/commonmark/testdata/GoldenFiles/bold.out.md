<!--------------------------------------
                Basics
--------------------------------------->

<!-- inside a normal text -->

some **bold** and **bold** text

<!-- with many spaces -->

some **bold** and **bold** text

<!-- without spaces -->

some**bold**and**bold**text

* * *

<!-- empty -->

some text

some text

some text

sometext

some text

some text

<!--------------------------------------
                Intra-Word
--------------------------------------->

normal**bold**normal

**bold**normal**bold**

<!-- underscore inside a word -->

snake_case_name

IMG_2024_01.jpg

größe_ändern

https://example.com/my_page_name

**max_file_size** and *max_file_size*

<!-- underscore not inside a word -->

\_private_ and \_\_init\__

two\_\_underscores

\_leading and trailing_

file\_(1)\_final

file\_**name**\_final

<!-- asterisk inside a word -->

2\*3\*4

<!--------------------------------------
                Nested
--------------------------------------->

**very bold text**

**very bold text**

<!-- crazy nesting-->

***hello***

* * *

***hello***

<!--------------------------------------
                Adjacent
--------------------------------------->

<!-- next to each other -->

**bold onebold two**

***one*** ***two***

<!-- next to each other, but nested in spans -->

**ab**

**ab**

**abc**

* * *

**a** **b**

**Von Max Mustermann,** **Berlin**

<!-- empty element in between -->

**onetwo**

*onetwo*

**onetwo**

**onetwo**

**one****two**

**one****two**

**one****two**

**one** **two**

**one** **two**

<!-- bold and italic next to each other -->

**Price**:*10 €*

*by***Anna**

**new**(*since 2024)*

**one***two***three**

**one** *`two`*

**one**[*two*](/)

***both*italic**

***both*bold**

**bold *both*italic**

*italicboth bold*

<!-- next to each other, but the first one is nested in a span -->

**onetwo**

**onetwo**

**one** **two**

<!-- asterisk directly after bold or italic -->

**Price**\*

*Price*\* incl. VAT

\**Price*

<!--------------------------------------
                Combinations
--------------------------------------->

***bold and italic***

***italic and bold***

<!--------------------------------------
        Punctuation at Edges 
--------------------------------------->

before*middle*after

* * *

before.*middle*after

before*middle*.after

before.*middle*.after

* * *

before *.middle* after

before *middle.* after

before *.middle.* after

* * *

before?*!!middle?!*!after

* * *

before-*middle*-after

before-*middle*-after

* * *

check it out.

check it out?

check it out!*!!*

!just after

just before!

* * *

#### heading

*!italic!*

#### heading

**see here:**

> blockquote

**see here:**

paragraph

[*one.*](/)[two](/) [*one.*](/)[two](/)

* * *

<!-- punctuation next to a letter -->

**Note**:please read this

the price(**incl. VAT**)is final

**10**€per month

これは「**重要**」です

the***last***.word

first**line one.**  
**line two**.last

<!-- link, image or code next to a letter -->

please**see [the docs](/docs)** first

our **![logo](/logo.png)** logo

please**run `go test`** first

please run **`go test`**.

<!-- image without src is not displayed -->

our**new**logo

ourlogo

**Note**:please read this

**onetwo**

before after

* * *

<!-- TODO: the movement of this puncuation is not really nessesary... -->

before

*!paragraph!*

after

<!--------------------------------------
        Asterisks inside
--------------------------------------->

**\* Required fields**

**Price\* incl. VAT**

*Price\* incl. VAT*

**2 \* 3**

**Price\* *incl. VAT***

**Name\***  
**\* Required**

<!-- no escaping needed outside -->

\* Required **fields**

Price* incl. **VAT**

2 * 3