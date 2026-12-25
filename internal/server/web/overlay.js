const overlay = document.querySelector('.overlay');
const summary = document.querySelector('.summary');
const footer = document.querySelector('.meta');
const status = document.querySelector('.status');
let latest = { status: 'waiting', summary: '' };
let renderedText = summary.textContent;
let renderedHTML = '';

function fit() {
  const panel = getComputedStyle(overlay);
  const body = getComputedStyle(document.body);
  const fixed = [body.paddingTop, body.paddingBottom, panel.paddingTop, panel.paddingBottom,
    panel.borderTopWidth, panel.borderBottomWidth].reduce((total, px) => total + parseFloat(px), 0);
  const details = footer.hidden ? 0 : footer.offsetHeight + parseFloat(getComputedStyle(footer).marginTop);
  const available = innerHeight - fixed - details;
  const lines = Math.floor(available / parseFloat(getComputedStyle(summary).lineHeight));
  summary.style.setProperty('--lines', Math.max(1, Math.min(12, lines)));
  summary.style.setProperty('--content-height', `${Math.max(0, available)}px`);
}

function render(value, connected) {
  const current = connected ? value.status : (value.summary ? 'stale' : 'unavailable');
  const text = value.summary || (current === 'waiting' ? '要約を準備中' : '要約を取得できません');
  const html = value.summary_html || '';
  const statusText = current === 'stale' ? '更新できません' : '';
  const bodyChanged = renderedText !== text || renderedHTML !== html;
  const changed = bodyChanged || overlay.dataset.status !== current ||
    status.textContent !== statusText;
  if (!changed) return;
  overlay.dataset.status = current;
  if (bodyChanged) {
    summary.classList.toggle('summary--markdown', Boolean(html));
    // This field contains only the server's allowlisted Markdown rendering.
    if (html) summary.innerHTML = html;
    else summary.textContent = text;
    summary.scrollTop = 0;
    renderedText = text;
    renderedHTML = html;
  }
  status.textContent = statusText;
  footer.hidden = !statusText;
  fit();
}

window.addEventListener('resize', fit);
fit();

const events = new EventSource('/api/summary/events');
events.addEventListener('message', event => {
  latest = JSON.parse(event.data);
  render(latest, true);
});
events.addEventListener('error', () => render(latest, false));
