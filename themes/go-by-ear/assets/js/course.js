for (const directory of document.querySelectorAll("[data-directory]")) {
  const filter = directory.querySelector("[data-filter]");
  const search = filter.querySelector("input");
  const status = filter.querySelector("[data-results]");
  const outline = directory.querySelector("[data-module-nav]");
  const empty = directory.querySelector("[data-no-results]");
  const normalize = (value) => value.toLowerCase().replace(/[^a-z0-9]+/g, " ").trim();
  const modules = Array.from(directory.querySelectorAll("[data-module]"), (element) => ({
    element,
    link: outline.querySelector(`a[href="#${element.id}"]`).closest("li"),
    episodes: Array.from(element.querySelectorAll("[data-episode]"), (episode) => ({
      element: episode,
      searchable: normalize(episode.dataset.search),
    })),
  }));

  function filterEpisodes() {
    const query = normalize(search.value);
    const words = query ? query.split(" ") : [];
    let total = 0;

    for (const { element, link, episodes } of modules) {
      let matches = 0;
      for (const episode of episodes) {
        const found = words.every((word) => episode.searchable.includes(word));
        episode.element.hidden = !found;
        if (found) matches += 1;
      }
      element.hidden = matches === 0;
      link.hidden = matches === 0;
      total += matches;
    }

    outline.hidden = total === 0;
    empty.hidden = total > 0;
    status.textContent = query ? `${total} ${total === 1 ? "episode" : "episodes"} found` : "";
  }

  search.addEventListener("input", filterEpisodes);
  filter.hidden = false;
  filterEpisodes();
}

for (const player of document.querySelectorAll("[data-player]")) {
  const voice = player.querySelector("[data-voice]");
  if (!voice) continue;

  const audio = player.querySelector("audio");
  const download = player.querySelector("[data-download]");

  function selectRecording() {
    const option = voice.selectedOptions[0];
    if (audio.getAttribute("src") === option.value) return;

    const wasPlaying = !audio.paused && !audio.ended;
    audio.src = option.value;
    download.href = option.value;
    download.download = option.dataset.downloadName;
    if (wasPlaying) audio.play().catch(() => {});
  }

  voice.addEventListener("change", selectRecording);
  voice.closest("label").hidden = false;
  selectRecording();
}
