const overlay = document.querySelector('.overlay');
const summary = document.querySelector('.summary');
const footer = document.querySelector('.meta');
const status = document.querySelector('.status');
const observed = document.querySelector('.observed');
const clock = new Intl.DateTimeFormat('ja-JP', { timeStyle: 'medium' });
let latest = { status: 'waiting', summary: '', observed_at: null };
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
  const timeText = value.observed_at ? clock.format(new Date(value.observed_at)) : '';
  const bodyChanged = renderedText !== text || renderedHTML !== html;
  const changed = bodyChanged || overlay.dataset.status !== current ||
    status.textContent !== statusText || observed.dateTime !== (value.observed_at || '');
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
  observed.dateTime = value.observed_at || '';
  observed.textContent = timeText;
  footer.hidden = !statusText && !timeText;
  fit();
}

async function poll() {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 1800);
  try {
    const response = await fetch('/api/summary', { signal: controller.signal, cache: 'no-store' });
    if (!response.ok) throw new Error(response.statusText);
    latest = await response.json();
    render(latest, true);
  } catch {
    render(latest, false);
  } finally {
    clearTimeout(timeout);
    setTimeout(poll, 2000);
  }
}

window.addEventListener('resize', fit);
fit();
poll();
