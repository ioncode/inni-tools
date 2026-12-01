importScripts('/wasm_exec.js');

let wasmReady = false;
const go = new Go();

// Колбэк для получения этапов прогресса прямо из Go
self.onInniProgress = (stage, percent) => {
  self.postMessage({ type: 'PROGRESS', stage, percent });
};

WebAssembly.instantiateStreaming(fetch('/wasm/pdf.wasm'), go.importObject)
  .then((result) => {
    go.run(result.instance);
    wasmReady = true;
    self.postMessage({ type: 'READY' });
  })
  .catch((err) => {
    self.postMessage({ type: 'ERROR', code: 'UNKNOWN', details: err.message });
  });

self.onmessage = (e) => {
  if (e.data.type === 'COMPRESS_PDF') {
    if (!wasmReady) {
      self.postMessage({ type: 'ERROR', code: 'WASM_NOT_READY' });
      return;
    }

    const mode = e.data.mode || 'balanced';
    const res = self.inniProcessPDF(e.data.bytes, mode);

    if (res.error) {
      self.postMessage({
        type: 'ERROR',
        code: 'PROCESS_FAILED',
        details: res.error,
      });
    } else {
      self.postMessage(
        {
          type: 'DONE',
          bytes: res.data,
          originalSize: res.originalSize,
          newSize: res.newSize,
          mode: res.mode,
        },
        [res.data.buffer]
      );
    }
  }
};
