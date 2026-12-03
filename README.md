# Go by Ear · Python to Go

Go by Ear is an audio-first course for Python developers learning Go. Across **44 episodes in 10 modules**, it uses familiar Python ideas to explain how Go programs handle data, model behavior, recover from errors, and coordinate concurrent work.

**[Listen to the course](https://pbedn.github.io/go-by-ear-python-to-go/)**

## What to expect

- **Listen anywhere.** Play an episode in your browser or download its MP3 for offline listening. Use the **Voice** menu to choose a reader when multiple recordings are available.
- **Think through examples as you listen.** The narration uses concrete scenarios and short mental exercises you can follow away from a screen.
- **Read and try the code afterward.** Every episode has a transcript. Technical notes explore the details, and standalone Go examples are available to read and download where provided.

The course starts with Go's design, static types, errors, slices, and interfaces. Later modules cover goroutines and channels, memory and allocation, standard-library APIs, testing, performance, and small-library design.

Start with [Why Does Go Exist?](https://pbedn.github.io/go-by-ear-python-to-go/episodes/01-why-go-exists/) or [browse the episodes by topic](https://pbedn.github.io/go-by-ear-python-to-go/#episodes).

## How it was built

The spoken scripts and technical notes are written in Markdown. A Python script renders the narration with Kokoro text-to-speech through ONNX Runtime, and FFmpeg encodes the audio as MP3.

Hugo builds the site from the lesson files using a custom HTML, CSS, and JavaScript theme. Go examples use Chroma syntax highlighting. GitHub Actions builds the site, and GitHub Pages serves the pages and recordings together.

For local development, content editing, and deployment, see the [maintainer guide](docs/maintaining-the-course.md).
