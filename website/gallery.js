(() => {
  const gallery = document.getElementById('screens');
  if (!gallery || !('IntersectionObserver' in window)) return;

  const stage = gallery.querySelector('.gallery-stage');
  const frame = stage.querySelector('.gallery-frame');
  const chapters = Array.from(gallery.querySelectorAll('.gallery-chapter'));
  const mode = window.matchMedia('(min-width: 56rem) and (min-height: 34rem) and (prefers-reduced-motion: no-preference)');
  let active = -1;
  let focusLine = 0;

  function updateChapter() {
    // On a tall screen the page can end before the last chapter reaches the preview.
    const lastTop = chapters[chapters.length - 1].getBoundingClientRect().top;
    const remainingScroll = document.documentElement.scrollHeight - innerHeight - scrollY;
    const readingLine = Math.max(focusLine, lastTop - remainingScroll + Math.min(96, innerHeight * .1));
    let next = 0;
    for (let i = 1; i < chapters.length; i++) {
      if (chapters[i].getBoundingClientRect().top > readingLine) break;
      next = i;
    }
    if (active === next) return;
    chapters[active]?.removeAttribute('aria-current');
    active = next;
    const chapter = chapters[active];
    const source = chapter.querySelector('.gallery-source');
    chapter.setAttribute('aria-current', 'step');
    const image = source.querySelector('img').cloneNode();
    function show() {
      if (active !== next || !mode.matches) return;
      stage.href = source.href;
      stage.dataset.previewTitle = source.dataset.previewTitle;
      stage.setAttribute('aria-label', source.getAttribute('aria-label'));
      frame.replaceChildren(image);
    }
    // Keep the visible picture and its original link together while the next picture loads.
    if (frame.firstElementChild && !image.complete && image.decode) {
      image.loading = 'eager';
      image.decode().then(show, show);
    } else {
      show();
    }
  }

  const observer = new IntersectionObserver((entries) => {
    if (mode.matches && entries[entries.length - 1].isIntersecting) {
      updateChapter();
      window.addEventListener('scroll', updateChapter, {passive: true});
    } else {
      window.removeEventListener('scroll', updateChapter);
    }
  });

  function setLayout() {
    observer.disconnect();
    window.removeEventListener('scroll', updateChapter);
    gallery.classList.toggle('gallery-linked', mode.matches);
    stage.hidden = !mode.matches;
    if (!mode.matches) {
      chapters[active]?.removeAttribute('aria-current');
      active = -1;
      return;
    }
    focusLine = parseFloat(getComputedStyle(stage).top) + frame.getBoundingClientRect().height / 2;
    updateChapter();
    observer.observe(gallery);
  }

  mode.addEventListener('change', setLayout);
  window.addEventListener('resize', setLayout);
  setLayout();
})();
