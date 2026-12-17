// Enhance the static first example; no timers, libraries or network calls.
(() => {
  const hero = document.querySelector('.hrun');
  const controls = hero?.querySelector('.hrun-choices');
  if (!controls) return;
  const buttons = [...controls.querySelectorAll('button[data-example]')];
  const slides = [...hero.querySelectorAll('.hrun-slide[data-slide]')];
  function select(button) {
    for (const option of buttons) {
      option.setAttribute('aria-pressed', String(option === button));
    }
    for (const slide of slides) {
      slide.setAttribute('aria-hidden', String(slide.dataset.slide !== button.dataset.example));
    }
    hero.dispatchEvent(new Event('examplechange'));
  }
  for (const button of buttons) button.addEventListener('click', () => select(button));
  controls.hidden = false;
})();
