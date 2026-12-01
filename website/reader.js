document.addEventListener('DOMContentLoaded', () => {
  const section = document.querySelector('#themes.rd-section');
  if (!section) return;

  const choices = section.querySelector('.rd-choices');
  const sheet = section.querySelector('.rd-sheet');
  const name = sheet.querySelector('.rd-current-name');
  const title = sheet.querySelector('.rd-title');
  const body = sheet.querySelector('.rd-body');
  const empty = sheet.querySelector('.rd-empty');
  const resume = section.querySelector('.rd-resume');
  const originals = section.querySelectorAll('[data-rd-original]');
  const editorReady = Boolean(document.querySelector('#ed-workbench[data-ready="true"]'));
  let turn;

  function selectTheme(event) {
    const choice = choices.querySelector('input:checked');
    sheet.dataset.rdTheme = choice.value;
    name.textContent = choice.closest('label').querySelector('.rd-option-name').textContent;
    originals.forEach((link) => { link.hidden = link.dataset.rdOriginal !== choice.value; });
    if (event) {
      turn?.cancel();
      if (!window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        turn = sheet.querySelector('.rd-page').animate?.(
          [{ opacity: .92, transform: 'translateY(2px)' }, { opacity: 1, transform: 'none' }],
          { duration: 140, easing: 'ease-out' }
        );
      }
    }
  }

  function syncWriting() {
    const source = document.getElementById('demo-rendered');
    if (!source) return;

    const sourceTitle = document.getElementById('ed-article-title');
    if (sourceTitle) title.textContent = sourceTitle.textContent;
    const copy = document.createDocumentFragment();
    const isEmpty = source.dataset.empty === 'true' || !source.hasChildNodes();
    if (!isEmpty) {
      source.childNodes.forEach((node) => copy.append(node.cloneNode(true)));
    }
    body.replaceChildren(copy);
    empty.hidden = !isEmpty;
    resume.hidden = isEmpty || !editorReady;
  }

  choices.addEventListener('change', selectTheme);
  document.addEventListener('myecho:preview-updated', syncWriting);
  selectTheme();
  syncWriting();
  section.querySelector('#themes-title').textContent = '给这篇文章换个主题。';
  section.querySelector('.rd-lede').textContent = editorReady
    ? '四种版式，读的都是你在上方写下的文字。' : '切换主题，看看同一篇文章的不同排版。';
  const readLink = document.querySelector('.ed-read-link');
  if (readLink) readLink.textContent = '用四种主题试读';
  empty.querySelector('a').hidden = !editorReady;
  choices.hidden = false;
});
