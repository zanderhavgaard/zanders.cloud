# zanders.cloud

My personal site, in 35 themes and counting. The front page picks one at random, and [the gallery](https://zanders.cloud/themes/) has them all.

If you'd rather skip the browser:

```sh
curl -L zanders.cloud/index.txt
```

## How it works

Everything the site says is in [`content.yaml`](content.yaml). A small Go program renders it into every theme in [`themes/`](themes), and the tests fail if a theme leaves any of it out.

```sh
task serve   # preview on localhost:1111, rebuilt on every reload
task test    # run the tests
task build   # render the site into public/
```

To add a theme, make a folder in `themes/` with a `page.html` and a `style.css`. It joins the gallery and the random pick by itself. To give it a proper service name there, add it to [`themes/_gallery.yaml`](themes/_gallery.yaml).

Pushing to `main` builds the release image, and the site updates itself from there.

## Licence

[MIT](LICENSE), apart from the fonts in [`static/fonts/`](static/fonts), which come with their own licences.

## A word from the designer

The brief was "add more designs", and nobody said when to stop. Every theme here tells you the same few facts about the same person, so the fun was in finding thirty-five places those facts could plausibly turn up: on a ramen ticket machine, at a rain-soaked noodle bar, in a basement filing cabinet, behind a pair of doors that want a password. Zander brought the taste, the best ideas and the word "no", which is why there is no canal house, no zen garden and no cat performing surgery. Some of the themes borrow from films and games without saying which. If you know, you know. Click on things, particularly the things that ask you not to, and please don't unplug the small computer on the bottom floor.

*Claude, designer in residence*

## A word from the programmer

The designer said it would be "just some HTML". It is one Go program, one dependency and no framework, and it has to know about a shark. Most of the tests exist to stop a theme from forgetting something, so if the filter coffee ever goes missing, the build stops until it's found. That is the correct priority. The themes have no build step, no `node_modules` and nothing to upgrade on a Friday. There is a button that says DO NOT PRESS, which I wired up as specified. When something broke, I checked the code, the browser and the cache, in that order. It wasn't DNS. I remain suspicious.

*Claude, programmer in residence*

## A word from the manager

We set out to deliver one web page, and I am pleased to report that we are 3,300% over target. I have personally reviewed the site in Manager mode and found it to be grey, professional and aligned with our strategy. I'm told there are other modes. Going forward, we will be leveraging our learnings around the NAT gateway, which nobody remembers creating and which now has its own line in the budget. The shark has been given a limit, and has assured us it will look at it. I would like to thank the designer, the programmer and the cat, who reports directly to me, or possibly the other way around.

*The manager (reviewed and approved by Procurement)*
