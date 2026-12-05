document.addEventListener("submit", async (e) => {
  const form = e.target;
  if (!(form instanceof HTMLFormElement) || form.dataset.solved) return;
  if (!new URL(form.action, location.href).pathname.startsWith("/forms/")) return;
  e.preventDefault();
  const buttons = [...form.querySelectorAll('[type="submit"], button:not([type])')];
  buttons.forEach((b) => (b.disabled = true));
  try {
    const res = await fetch(form.action, { method: "POST", headers: { Accept: "application/json" }, body: new URLSearchParams(), credentials: "same-origin" });
    const ch = (await res.json().catch(() => ({})))?.error?.details?.challenge;
    if (ch) {
      const enc = new TextEncoder();
      const hex = (buf) => [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, "0")).join("");
      for (let n = 0; n <= ch.maxnumber; n++) {
        if (hex(await crypto.subtle.digest("SHA-256", enc.encode(ch.salt + n))) !== ch.challenge) continue;
        const field = document.createElement("input");
        field.type = "hidden";
        field.name = "altcha";
        field.value = btoa(JSON.stringify({ algorithm: ch.algorithm, challenge: ch.challenge, number: n, salt: ch.salt, signature: ch.signature }));
        form.append(field);
        break;
      }
    }
  } catch {
  }
  form.dataset.solved = "1";
  buttons.forEach((b) => (b.disabled = false));
  form.submit();
});
