const form = document.querySelector('form');
const notice = document.querySelector('#notice');

function notify(message, error = false) {
  notice.textContent = message;
  notice.classList.toggle('error', error);
}

async function copyText(value, message = '已复制') {
  try {
    await navigator.clipboard.writeText(value);
    if (message || notice.classList.contains('error')) notify(message);
    return true;
  } catch {
    const field = document.createElement('textarea');
    field.value = value;
    field.style.position = 'fixed';
    document.body.append(field);
    field.select();
    let copied = false;
    try { copied = document.execCommand('copy'); }
    catch {}
    field.remove();
    if (!copied || message || notice.classList.contains('error')) notify(copied ? message : '请手动复制', !copied);
    return copied;
  }
}

function setupCopy(button, label, getValue) {
  button.type = 'button';
  button.className = 'copy-icon';
  button.title = label;
  button.setAttribute('aria-label', label);
  button.innerHTML = `<svg viewBox="0 0 24 24" width="19" height="19" aria-hidden="true">
    <g><rect x="8" y="8" width="13" height="13" rx="3"/>
    <path d="M15 5V4a2 2 0 0 0-2-2H5a3 3 0 0 0-3 3v8a2 2 0 0 0 2 2h1"/></g>
    <path class="check" d="m4 12 5 5L20 6"/>
  </svg>`;
  let timer;
  button.onclick = async () => {
    clearTimeout(timer);
    button.classList.remove('copied');
    if (await copyText(getValue(), '')) {
      button.classList.add('copied');
      timer = setTimeout(() => button.classList.remove('copied'), 1500);
    }
  };
}

function handleSubmit(pending, success) {
  form.onsubmit = async event => {
    event.preventDefault();
    const submit = form.querySelector('button');
    if (submit.disabled) return;
    const data = new FormData(form);
    const body = form.enctype === 'multipart/form-data' ? data : new URLSearchParams(data);
    const controls = Array.from(form.elements);
    controls.forEach(el => el.disabled = true);
    notify(pending);
    let result;
    try {
      const response = await fetch(form.action, { method: 'POST', body });
      if (!response.ok) throw new Error();
      result = await response.json();
    } catch {
      notify('请求失败，请检查网络后重试。', true);
      return;
    } finally {
      controls.forEach(el => el.disabled = false);
    }
    success(result);
  };
}
