// API key visibility is loaded only when Show is pressed
const savedKeys = new WeakSet();

export async function toggleSecret(i, b, provider) {
  const on = i.dataset.secretShown !== "true";
  if (on && !i.value && provider?.key.set) {
    i.value = (await api("provider/key", { id: provider.id })).key;
    savedKeys.add(i);
  } else if (!on) {
    if (savedKeys.has(i) && !draft.key) i.value = "";
    savedKeys.delete(i);
  }
  if (on) i.dataset.secretShown = "true"; else delete i.dataset.secretShown;
  i.hidden = !on && !CSS.supports("-webkit-text-security", "disc");
  b.textContent = t(on ? "Hide" : "Show");
  if (on) i.focus(NO_SCROLL); else if (i.hidden) b.focus(NO_SCROLL);
}
