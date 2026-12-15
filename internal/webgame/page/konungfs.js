// File access for the WASM build (internal/gamefs, js.go): game resources are
// fetched relative to the page; files the game writes (KONUNG.CFG, saves)
// are stored in IndexedDB.
globalThis.konungFS = (() => {
  // Two stores: "files" holds what the game writes (settings, saves, the
  // network files fetched from a server), "game" holds the original game's
  // files the player picked (Blobs, key = assets/Konung/<name>).
  const DB = "konung", FILES = "files", GAME = "game", PREFIX = "assets/Konung/";
  const status = () => document.getElementById("status");
  let dbPromise;
  const db = () => dbPromise ??= new Promise((resolve, reject) => {
    const r = indexedDB.open(DB, 2);
    r.onupgradeneeded = () => {
      for (const n of [FILES, GAME]) if (!r.result.objectStoreNames.contains(n)) r.result.createObjectStore(n);
    };
    r.onsuccess = () => resolve(r.result);
    r.onerror = () => reject(r.error);
  });
  const req = r => new Promise((resolve, reject) => { r.onsuccess = () => resolve(r.result); r.onerror = () => reject(r.error); });
  const done = tx => new Promise((resolve, reject) => { tx.oncomplete = () => resolve(); tx.onerror = () => reject(tx.error); tx.onabort = () => reject(tx.error); });
  let pending = 0;
  return {
    async fetch(name) {
      const s = status();
      pending++;
      if (s) s.textContent = "Loading " + name + "…";
      try {
        const r = await fetch(name);
        if (!r.ok) throw new Error(name + ": HTTP " + r.status);
        return new Uint8Array(await r.arrayBuffer());
      } finally {
        if (--pending === 0 && s) s.textContent = "";
      }
    },
    // load returns every stored [name, Uint8Array]; without IndexedDB
    // (e.g. some private modes) nothing is stored.
    async load() {
      let d;
      try { d = await db(); } catch (e) { console.warn("IndexedDB unavailable; saves will not persist:", e); return []; }
      return new Promise((resolve, reject) => {
        const out = [];
        const c = d.transaction(FILES, "readonly").objectStore(FILES).openCursor();
        c.onsuccess = () => {
          const cur = c.result;
          if (cur) { out.push([cur.key, cur.value]); cur.continue(); } else resolve(out);
        };
        c.onerror = () => reject(c.error);
      });
    },
    async put(name, data) {
      let d;
      try { d = await db(); } catch (e) { return; }
      const tx = d.transaction(FILES, "readwrite");
      tx.objectStore(FILES).put(data, name);
      return done(tx);
    },
    // gameNames lists the picked game files' stored names.
    async gameNames() {
      try { return await req((await db()).transaction(GAME, "readonly").objectStore(GAME).getAllKeys()); } catch (e) { return []; }
    },
    // readGame returns a picked game file's bytes.
    async readGame(name) {
      const blob = await req((await db()).transaction(GAME, "readonly").objectStore(GAME).get(name));
      if (!blob) throw new Error(name + ": not stored");
      return new Uint8Array(await blob.arrayBuffer());
    },
    // pickGame stores the allowed files of a picked folder (a FileList from
    // <input webkitdirectory>) and imports its saves when the browser has
    // none. info is gamefiles.json: {pattern, required}. It returns the
    // required files that are missing.
    async pickGame(files, info, progress) {
      const allow = new RegExp(info.pattern, "i");
      const list = [...files].filter(f => {
        const parts = (f.webkitRelativePath || f.name).split("/");
        return parts.length <= 2 && allow.test(parts[parts.length - 1]);
      });
      const d = await db();
      await done((() => { const tx = d.transaction(GAME, "readwrite"); tx.objectStore(GAME).clear(); return tx; })());
      let n = 0;
      const have = new Set();
      for (const f of list) {
        const tx = d.transaction(GAME, "readwrite");
        tx.objectStore(GAME).put(f, PREFIX + f.name);
        await done(tx);
        have.add(f.name.toLowerCase());
        if (progress) progress(++n, list.length, f.name);
      }
      // The original's saves and settings, only when there are none yet.
      const saves = list.filter(f => /^konung\.(cfg|sav|sa\d)$/i.test(f.name));
      const existing = await this.load();
      if (!existing.some(([k]) => /^assets\/konung\/konung\.(cfg|sav|sa\d)$/i.test(k))) {
        for (const f of saves) await this.put(PREFIX + f.name.toUpperCase(), new Uint8Array(await f.arrayBuffer()));
      }
      return info.required.filter(r => !have.has(r.toLowerCase()));
    },
    async clearGame() {
      const d = await db();
      const tx = d.transaction(GAME, "readwrite");
      tx.objectStore(GAME).clear();
      await done(tx);
    },
  };
})();

// Films (internal/game/film_js.go): a <video> over the game's film
// rectangle. Ebitengine scales the screen to fit the canvas and centres it,
// so the rectangle is placed the same way. Input stays with the canvas.
globalThis.konungFilm = (() => {
  function place(v) {
    const c = document.querySelector("canvas");
    if (!c) return;
    const b = c.getBoundingClientRect(), [x, y, w, h, sw, sh] = v.konungRect;
    const s = Math.min(b.width / sw, b.height / sh);
    const ox = b.left + (b.width - sw * s) / 2, oy = b.top + (b.height - sh * s) / 2;
    Object.assign(v.style, {
      left: ox + x * s + "px", top: oy + y * s + "px", width: w * s + "px", height: h * s + "px",
    });
  }
  return {
    open(src, x, y, w, h, sw, sh) {
      const v = document.createElement("video");
      v.konungRect = [x, y, w, h, sw, sh];
      v.playsInline = true;
      v.preload = "auto";
      Object.assign(v.style, { position: "fixed", pointerEvents: "none", objectFit: "fill", zIndex: 10, background: "#000" });
      v.addEventListener("error", () => { v.konungFailed = true; });
      v.src = src;
      document.body.appendChild(v);
      place(v);
      v.konungResize = () => place(v);
      window.addEventListener("resize", v.konungResize);
      // Without a user gesture yet (the start-up poster) sound is blocked:
      // play muted rather than not at all.
      v.play().catch(() => { v.muted = true; return v.play(); }).catch(() => { v.konungFailed = true; });
      return v;
    },
    ended(v) { return v.ended || !!v.konungFailed; },
    close(v) {
      window.removeEventListener("resize", v.konungResize);
      v.pause();
      v.removeAttribute("src");
      v.load();
      v.remove();
    },
  };
})();

// Music (internal/game/audio_js.go): a MUSICS.RES track (Ogg Vorbis) in an
// <audio> element. Before the first user gesture the browser blocks
// playback; the track then starts on the first click or key.
globalThis.konungMusic = (() => {
  return {
    open(bytes) {
      const url = URL.createObjectURL(new Blob([bytes], { type: "audio/ogg" }));
      const a = new Audio(url);
      a.konungURL = url;
      a.volume = 0;
      a.addEventListener("error", () => { a.konungFailed = true; });
      a.konungUnhook = () => { removeEventListener("pointerdown", a.konungStart); removeEventListener("keydown", a.konungStart); };
      a.konungStart = () => { a.konungUnhook(); a.play().catch(() => {}); };
      a.play().catch(() => {
        addEventListener("pointerdown", a.konungStart);
        addEventListener("keydown", a.konungStart);
      });
      return a;
    },
    volume(a, v) { a.volume = Math.max(0, Math.min(1, v)); },
    playing(a) { return !a.ended && !a.konungFailed; },
    close(a) {
      a.konungUnhook();
      a.pause();
      a.removeAttribute("src");
      a.load();
      URL.revokeObjectURL(a.konungURL);
    },
  };
})();
