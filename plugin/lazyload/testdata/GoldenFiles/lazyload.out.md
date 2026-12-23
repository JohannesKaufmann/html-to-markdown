# Lazy Loading

## The src is missing

![Cat](/cat.jpg)

![Cat](/cat.jpg "Our cat")

## The src is a placeholder

![Inline image](/cat.jpg)

![Image file](/cat.jpg)

![Small preview](/cat.jpg?width=1200)

## The image is already loaded

![Cat](/cat.jpg)

## Not lazy loaded

![Cat](/cat.jpg)

![Other attribute](/cat.jpg)

![Inline image](data:image/gif;base64,abcdefghij)

## Srcset

![Cat](/cat-800.jpg)

![Placeholder in both](/cat-800.jpg)

![The src is used first](/cat.jpg)

## Picture

![Cat](/cat-desktop.jpg)

## With noscript

![Cat](/cat.jpg)

## Next to other content

This is **our cat** ![Cat](/cat.jpg)and [![Dog](/dog.jpg)](/dogs)