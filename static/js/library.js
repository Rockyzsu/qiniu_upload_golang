const grid = document.querySelector('.grid');
const pages = document.querySelector('#pages');
const number = pages.querySelector('input');
const [prev, jump, next] = pages.querySelectorAll('button');
const walk = form.getAttribute('action') === '/w';
const preview = form.getAttribute('action') === '/jump';
let current = 1;

function go(page) {
  if (form.elements.password.disabled) return;
  number.value = page;
  if (!number.reportValidity() || !page) return;
  form.elements.page.value = walk ? page - 1 : page;
  form.requestSubmit();
}
prev.onclick = () => go(current - 1);
next.onclick = () => go(current + 1);
jump.onclick = () => go(number.valueAsNumber);
number.onkeydown = e => { if (e.key === 'Enter') jump.click(); };
form.oninput = () => {
  form.elements.page.value = walk ? 0 : 1;
  pages.hidden = true;
  grid.replaceChildren();
  notify('');
};

async function remove(item, button) {
  if (!confirm('确定删除这张图片？删除后无法恢复。')) return;
  button.disabled = true;
  try {
    const response = await fetch(walk ? '/d' : '/image/remove_id', {
      method: 'POST',
      body: new URLSearchParams(walk ? {password: form.elements.password.value, url: item.url} : {id: item.id})
    });
    const data = await response.json();
    if (data.status !== 1 || data.data !== 1) throw new Error();
    if (button.isConnected) go(grid.childElementCount === 1 && current > 1 ? current - 1 : current);
  } catch {
    notify('删除失败，请重新查询。', true);
  } finally {
    button.disabled = false;
  }
}

function card(item) {
  const article = document.createElement('article');
  const link = document.createElement('a');
  link.textContent = item.url;
  if (/^https?:\/\//i.test(item.url)) {
    link.href = item.url;
    link.target = '_blank';
    link.rel = 'noopener';
    if (walk || preview) {
      const image = new Image();
      image.loading = 'lazy';
      image.alt = '查看原图';
      image.src = item.url;
      link.prepend(image);
    }
  }
  article.append(link);
  if (item.note) {
    const note = document.createElement('p');
    note.textContent = item.note;
    article.append(note);
  }
  const row = document.createElement('div');
  row.className = 'row';
  const info = document.createElement('small');
  info.textContent = walk ? '' : '#' + item.id + ' · ' + item.updated;
  const copy = document.createElement('button');
  copy.className = 'quiet';
  copy.textContent = '复制';
  copy.onclick = () => copyText(item.url);
  row.append(info, copy);
  if (preview || walk) {
    const del = document.createElement('button');
    del.className = 'danger';
    del.textContent = '删除';
    del.onclick = () => remove(item, del);
    row.append(del);
  }
  article.append(row);
  return article;
}

handleSubmit('正在查询…', data => {
  pages.hidden = true;
  grid.replaceChildren();
  if (data.status === 0) return notify('密码错误，请重新输入。', true);
  const items = walk ? data.TotalImage?.map(url => ({url})) : data.ret_data;
  if (!items?.length) return notify('暂无图片。');
  grid.append(...items.map(card));
  notify('共 ' + (data.total_count ?? items.length) + ' 条记录');
  if (!walk && !preview) return;
  current = walk ? Number(form.elements.page.value) + 1 : data.current_page;
  const total = Math.ceil(data.total_count / (walk ? 20 : Number(form.elements.count.value)));
  number.value = current;
  number.max = total;
  pages.querySelector('span').textContent = '/ ' + total + ' 页';
  prev.disabled = current <= 1;
  next.disabled = current >= total;
  pages.hidden = total <= 1;
});
