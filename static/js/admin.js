// Admin editöründe imlecin olduğu yere Markdown ekler.
window.insertMarkdown = function (textarea, markdown) {
  if (!textarea) return;
  const start = textarea.selectionStart || 0;
  const end = textarea.selectionEnd || 0;
  const before = textarea.value.slice(0, start);
  const after = textarea.value.slice(end);
  textarea.value = before + markdown + after;
  const position = start + markdown.length;
  textarea.focus();
  textarea.setSelectionRange(position, position);
  textarea.dispatchEvent(new Event("input", { bubbles: true }));
  textarea.dispatchEvent(new KeyboardEvent("keyup", { bubbles: true }));
};
