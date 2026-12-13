const form = document.querySelector('form');
const notice = document.querySelector('#notice');

function notify(message, error = false) {
  notice.textContent = message;
  notice.classList.toggle('error', error);
}

async function copyText(value, message = '已复制') {
  try {
    await navigator.clipboard.writeText(value);
    notify(message);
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
    notify(copied ? message : '无法自动复制，请手动选择并复制。', !copied);
  }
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
