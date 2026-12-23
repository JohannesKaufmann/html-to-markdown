<!--simple blockquote-->

> First Line Second Line Third Line

<!--empty blockquote-->

<!--with one break-->

> Line A  
> Line B

<!--with multiple breaks-->

> Start Line
> 
> End Line

> Start Line
> 
> End Line

<!--large blockquote-->

> Paragraph 1
> 
> Paragraph 2
> 
> Paragraph 3

<!--nested blockquote-->

> before
> 
> > nested
> 
> after

<!--other elements inside blockquote-->

> ## Heading
> 
> 1. List Item 1
> 2. List Item 2
> 
> A code block:
> 
> ```
> code block content
> ```

<!--code block inside blockquote (issue #183)-->

> ```
> line 1
> line 2
> ```

<!--code block with leading newline inside blockquote (issue #183)-->

> ```
> 
> line 1
> line 2
> line 3
> ```

<!--code block with empty lines inside blockquote-->

> ```
> line 1
> 
> line 3
> ```

<!--code block with language inside blockquote-->

> ```go
> func main() {
> 	fmt.Println("hello")
> }
> ```

<!--code block inside nested blockquote-->

> > ```
> > line 1
> > line 2
> > ```

<!--code block inside list inside blockquote-->

> - ```
>   line 1
>   line 2
>   ```
> 
> <!--THE END-->

<!--code block inside blockquote inside list-->

- > ```
  > line 1
  > line 2
  > ```

<!--------------------------------------
            Special Characters
--------------------------------------->

Not a &gt; blockquote

&gt; not a blockquote

<!--start of the line inside a blockquote-->

> Stay curious.
> 
> \- Jane Doe

> 1\. Install the app

> \# make install

> Total  
> \---

> > \+ nested

- > \- inside a list

<!--no escaping needed inside a blockquote-->

> #1 seller - since 2020