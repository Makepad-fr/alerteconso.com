if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/sw.js').catch(() => {
    // The online site remains usable if service workers are unavailable.
  });
}
