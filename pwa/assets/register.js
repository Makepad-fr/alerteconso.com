if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(() => {
    // The online site remains usable if service workers are unavailable.
  });
}

(() => {
  const standalone = matchMedia('(display-mode: standalone)');
  const ios = /iPad|iPhone|iPod/.test(navigator.userAgent) ||
    (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1);
  const mobile = ios || /Android|Mobile/.test(navigator.userAgent) || navigator.userAgentData?.mobile;
  if (!mobile || standalone.matches || navigator.standalone) return;

  let deferredPrompt;
  let dismissed = false;
  let installed = false;
  const panel = document.createElement('section');
  panel.id = 'pwa-install';
  panel.setAttribute('aria-labelledby', 'pwa-install-title');
  panel.innerHTML = `
    <div><strong id="pwa-install-title">Installer AlerteConso</strong>
    <p id="pwa-install-help"></p></div>
    <div class="pwa-actions"><button type="button" id="pwa-install-button" hidden>Installer</button>
    <button type="button" id="pwa-install-dismiss">Plus tard</button></div>`;
  const style = document.createElement('style');
  style.textContent = `
    #pwa-install { position:sticky; top:0; z-index:1000; display:flex; flex-wrap:wrap; align-items:center;
      justify-content:space-between; gap:12px; padding:16px max(16px, env(safe-area-inset-right)) 16px max(16px, env(safe-area-inset-left));
      padding-top:max(16px, env(safe-area-inset-top)); background:var(--surface, #fff); color:var(--text, #101828);
      border-bottom:1px solid var(--separator, #DFE5E9); font:14px/1.5 system-ui; }
    #pwa-install[hidden], #pwa-install button[hidden] {display:none}
    #pwa-install p {margin:4px 0 0; max-width:42rem}
    #pwa-install .pwa-actions {display:flex; gap:8px; flex-wrap:wrap}
    #pwa-install button {min-height:44px; padding:10px 16px; border:1px solid #667085; border-radius:10px;
      background:var(--surface, #fff); color:var(--text, #101828); font:inherit; cursor:pointer}
    #pwa-install #pwa-install-button {background:#223642; color:#fff; border-color:#223642}
    #pwa-install button:focus-visible {outline:3px solid #668ca3; outline-offset:2px}
  `;
  document.head.append(style);
  document.body.prepend(panel);
  const help = panel.querySelector('#pwa-install-help');
  const install = panel.querySelector('#pwa-install-button');
  function instructions() {
    help.textContent = ios
      ? 'Dans le menu de partage du navigateur, choisissez « Sur l’écran d’accueil ». Si cette option est absente, ouvrez ce site dans Safari.'
      : 'Dans le menu de votre navigateur, choisissez « Installer l’application » ou « Ajouter à l’écran d’accueil ». Si cette option est absente, ouvrez ce site dans Chrome.';
  }
  instructions();
  panel.querySelector('#pwa-install-dismiss').addEventListener('click', () => {
    dismissed = true;
    panel.hidden = true;
  });
  window.addEventListener('beforeinstallprompt', event => {
    event.preventDefault();
    deferredPrompt = event;
    if (dismissed) return;
    help.textContent = 'Retrouvez les rappels produits directement depuis votre écran d’accueil.';
    install.hidden = false;
  });
  install.addEventListener('click', async () => {
    if (!deferredPrompt) return;
    const prompt = deferredPrompt;
    deferredPrompt = null;
    install.hidden = true;
    try {
      await prompt.prompt();
      const choice = await prompt.userChoice;
      if (choice.outcome === 'accepted') { installed = true; panel.hidden = true; return; }
    } catch (_) {
      // A consumed or unavailable browser prompt falls back to manual instructions.
    }
    instructions();
  });
  window.addEventListener('appinstalled', () => { installed = true; panel.hidden = true; deferredPrompt = null; });
  standalone.addEventListener('change', event => { if (event.matches) panel.hidden = true; });
  // Returning through the back/forward cache counts as opening the page again.
  window.addEventListener('pageshow', event => {
    if (event.persisted && !installed && !standalone.matches && !navigator.standalone) {
      dismissed = false;
      panel.hidden = false;
      if (deferredPrompt) {
        help.textContent = 'Retrouvez les rappels produits directement depuis votre écran d’accueil.';
        install.hidden = false;
      }
    }
  });
})();
