# Maintaining Go by Ear

## Run locally

Install the standard build of Hugo and run this from the **repository root**. The GitHub workflow uses Hugo **0.147.9**. [Hugo installation](https://gohugo.io/installation/)

```sh
hugo server
```

Open [http://localhost:1313/](http://localhost:1313/). Run `hugo --minify` from the same directory to build the static site into `public/`.

## Publish on GitHub Pages

1. Use the course repository or create a repository for your own copy. A public repository supports GitHub Pages on GitHub Free. [Course repository](https://github.com/pbedn/go-by-ear-python-to-go)
2. Commit the Hugo source, including the Pages workflow and the MP3s in `content/episodes/`, then push to `master`. [GitHub Pages workflow](../.github/workflows/pages.yml)
3. In the repository's **Settings → Pages**, set **Source** to **GitHub Actions**.
4. If the first push happened before Pages was configured, select **Actions → Deploy Hugo to GitHub Pages → Run workflow**. Future pushes to `master` trigger deployment automatically.

The deployment run and **Settings → Pages** show the published URL. For a fork, the URL path follows the repository name. The workflow passes that URL to Hugo so page and MP3 links use the correct path. [Live course](https://pbedn.github.io/go-by-ear-python-to-go/) · [Hugo deployment guide](https://gohugo.io/host-and-deploy/deploy-to-github-pages/)

Keep the MP3s as ordinary Git files. The recordings alone currently take about 981 MiB. Check the size of `public/` before adding more audio. GitHub Pages allows up to 1 GB for the published site. [GitHub Pages limits](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits)

## Edit the course

Each folder in `content/episodes/` is a self-contained Hugo page bundle.

| File | What it contains |
| --- | --- |
| `index.md` | Episode title, order, module, duration, and technical notes |
| `narration.md` | Transcript |
| `narration.<voice>.kokoro.mp3` | Audio recording, for example `narration.af_heart.kokoro.mp3` |
| `examples.go`, `examples_test.go` | Go source shown inline and available to download |
| `lesson.md` | Optional companion reading when the technical notes and lesson are separate |

To add a voice, drop the MP3 directly into the episode's folder. The **Voice** picker appears when there is more than one recording. The player starts with Heart (`af_heart`) when available and otherwise uses the first MP3 by filename. The download follows the selected voice. Kokoro names such as `bf_emma` appear as **Emma · British female**. Other MP3s appear under their filenames. [Kokoro voice list](https://huggingface.co/hexgrad/Kokoro-82M/blob/main/VOICES.md)

To add an episode, copy a bundle, update its title and slug, and set `weight` to the episode number. Use the appropriate module ID and set `duration` and `duration_label` from the default recording. Leave the body empty for an audio-and-transcript episode. [Module list](../data/modules.toml)

The site's layouts, styling, and scripts live in the [Hugo theme](../themes/go-by-ear/).
