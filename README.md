# Go by Ear · Python to Go

An audio-first Go course for Python developers. Each episode has an MP3 player, a download, and a transcript. Episodes with technical notes or Go examples include them on the same page. The home page groups the episodes into ten modules and lets readers search by title or episode number. The theme starts with the device's light or dark setting and remembers changes made with the header toggle.

## Run locally

Install [Hugo](https://gohugo.io/installation/) and run this from the directory containing this README. The GitHub workflow uses Hugo **0.147.9**. The standard build of Hugo is sufficient.

```sh
hugo server
```

Open [http://localhost:1313/](http://localhost:1313/). To build the static files locally, run `hugo --minify`. The output is written to `public/`.

## Publish on GitHub Pages

1. Create a GitHub repository, for example `go-by-ear`. A public repository supports GitHub Pages on GitHub Free.
2. Use **this site's folder** as the repository root. Commit the source, including `.github/workflows/pages.yml` and the MP3s under `content/episodes/`, and push to `main`.
3. In the repository's **Settings → Pages**, set **Source** to **GitHub Actions**.
4. Open **Actions → Deploy Hugo to GitHub Pages** and select **Run workflow** if the first push came before Pages was configured. Future pushes to `main` trigger deployment automatically.

For a project repository named `go-by-ear`, the site will be at **`https://<owner>.github.io/go-by-ear/`**. The deployment run and **Settings → Pages** show the actual URL. The workflow supplies Hugo with that base URL so links work under the repository path. The pages and MP3s are served from the same GitHub Pages site.

Keep the MP3s as ordinary Git files. The current audio library takes about 0.8 GB. GitHub Pages allows up to 1 GB for the published site, including new voices. [GitHub Pages limits](https://docs.github.com/en/pages/getting-started-with-github-pages/github-pages-limits) · [Hugo deployment guide](https://gohugo.io/host-and-deploy/deploy-to-github-pages/)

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

To add an episode, copy a bundle, update its title and slug, set `weight` to the episode number, and use the appropriate `module` ID from `data/modules.toml`. Set `duration` and `duration_label` from the default recording. Leave the body empty for an audio-and-transcript episode. The local theme lives in `themes/go-by-ear/`.
