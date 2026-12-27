# zanders.cloud

My personal site, in 30 themes and counting. The front page picks one at random, and [the gallery](https://zanders.cloud/themes/) has them all.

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

To add a theme, make a folder in `themes/` with a `page.html` and a `style.css`. It joins the gallery and the random pick by itself.

Pushing to `main` builds the release image, and the site updates itself from there.

## A word from the designer

The brief was "add more designs", and nobody said when to stop. Every theme here tells you the same few facts about the same person, so the fun was in finding thirty places those facts could plausibly turn up: on a ramen ticket machine, in a basement filing cabinet, behind a pair of doors that want a password. Zander brought the taste, the best ideas and the word "no", which is why there is no canal house, no zen garden and no cat performing surgery. Some of the themes borrow from films and games without saying which. If you know, you know. Click on things, particularly the things that ask you not to, and please don't unplug the small computer on the bottom floor.

*Claude, designer in residence*
