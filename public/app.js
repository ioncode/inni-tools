const engineStatus = document.getElementById('engineStatus');
const dropzone = document.getElementById('dropzone');
const selectBtn = document.getElementById('selectBtn');
const fileInput = document.getElementById('fileInput');
const statusBox = document.getElementById('statusBox');
const statusMessage = document.getElementById('statusMessage');
const progressWrap = document.getElementById('progressWrap');
const progressBar = document.getElementById('progressBar');
const statsBlock = document.getElementById('statsBlock');
const origSizeEl = document.getElementById('origSize');
const newSizeEl = document.getElementById('newSize');
const savedPercentEl = document.getElementById('savedPercent');
const downloadBtn = document.getElementById('downloadBtn');
const modeButtons = document.querySelectorAll('.mode-btn');
const detailedStatsEl = document.getElementById('detailedStats');

let currentFileName = 'document.pdf';
let currentBlobUrl = null;
let selectedMode = 'balanced';
let isProcessing = false;

engineStatus.textContent = t('engineLoading');

modeButtons.forEach((btn) => {
  btn.addEventListener('click', () => {
    if (isProcessing) return;
    modeButtons.forEach((b) => b.classList.remove('active'));
    btn.classList.add('active');
    selectedMode = btn.dataset.mode;
  });
});

// Определяем безопасный порог размера файла под конкретное устройство
function getSafeMemoryLimitBytes() {
  const isMobile = /Android|iPhone|iPad|iPod/i.test(navigator.userAgent);
  const deviceMemGB = navigator.deviceMemory || (isMobile ? 4 : 8);

  if (isMobile || deviceMemGB <= 4) {
    return 100 * 1024 * 1024; // 100 МБ для смартфонов и слабых ПК
  }
  return 350 * 1024 * 1024; // 350 МБ для десктопов
}

function setProgress(percent, stageKey) {
  progressWrap.style.display = 'block';
  progressBar.style.width = `${Math.min(100, Math.max(0, percent))}%`;
  if (stageKey) {
    statusMessage.textContent = tStage(stageKey);
  }
}

const worker = new Worker('/worker.js');

worker.onmessage = (e) => {
  const { type, bytes, originalSize, newSize, stats, stage, percent, code, details } = e.data;

  if (type === 'READY') {
    engineStatus.textContent = t('engineReady');
    selectBtn.disabled = false;
  }

  if (type === 'PROGRESS') {
    setProgress(percent, stage);
  }

  if (type === 'ERROR') {
    isProcessing = false;
    selectBtn.disabled = false;
    statusBox.classList.add('visible');
    progressWrap.style.display = 'none';
    statsBlock.style.display = 'none';
    downloadBtn.style.display = 'none';
    statusMessage.innerHTML = `<span style="color: #ef4444;">${tError(code, details)}</span>`;
    detailedStatsEl.style.display = 'none';
  }

  if (type === 'DONE') {
    isProcessing = false;
    selectBtn.disabled = false;

    if (currentBlobUrl) {
      URL.revokeObjectURL(currentBlobUrl);
    }

    const blob = new Blob([bytes], { type: 'application/pdf' });
    currentBlobUrl = URL.createObjectURL(blob);

    const saved = originalSize > 0
      ? Math.max(0, Math.round(((originalSize - newSize) / originalSize) * 100))
      : 0;

    origSizeEl.textContent = formatBytes(originalSize);
    newSizeEl.textContent = formatBytes(newSize);
    savedPercentEl.textContent = saved > 0 ? `-${saved}%` : t('optimized');

    setProgress(100, 'done');
    statsBlock.style.display = 'flex';
    renderDetailedStats(stats);

    downloadBtn.href = currentBlobUrl;
    downloadBtn.download = currentFileName.replace(/\.pdf$/i, '') + '_inni.pdf';
    downloadBtn.style.display = 'inline-block';
  }
};

function formatBytes(bytes) {
  if (bytes === 0) return `0 ${t('sizes')[0]}`;
  const k = 1024;
  const sizes = t('sizes');
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function renderDetailedStats(stats) {
  if (!stats) {
    detailedStatsEl.style.display = 'none';
    return;
  }

  const r = t('statsReport');
  const formatSaved = (bytes) => (bytes > 0 ? `-${formatBytes(bytes)}` : formatBytes(0));

  const cards = [
    {
    title: r.imagesTitle,
    saved: formatSaved(stats.images?.savedBytes || 0),
    meta: r.imagesMeta(
        stats.images?.found || 0,
        stats.images?.compressed || 0,
        stats.images?.resized || 0,
        stats.images?.scansOptimized || 0
    ),
    },
    {
    title: r.fontsTitle,
    saved: formatSaved(stats.fonts?.savedBytes || 0),
    meta: r.fontsMeta(stats.fonts?.optimized || 0),
    },
    {
    title: r.docTitle,
    saved: formatSaved(stats.document?.streamsSavedBytes || 0),
    meta: `${r.pages(stats.pages || 0)} • ${r.docMeta(stats.document || {})}`,
    },
];

  let html = cards
    .map(
      (c) => `
      <div class="stat-card">
        <div class="stat-card-header">
          <span>${c.title}</span>
          <span class="stat-card-saved">${c.saved}</span>
        </div>
        <div class="stat-card-meta">${c.meta}</div>
      </div>`
    )
    .join('');

  if (stats.totalErrors > 0) {
    html += `<div class="stat-warning">⚠️ ${r.errorsWarning(stats.totalErrors)}</div>`;
  }

  detailedStatsEl.innerHTML = html;
  detailedStatsEl.style.display = 'grid';
}

async function handleFile(file) {
  if (!file || file.type !== 'application/pdf') {
    alert(t('onlyPdf'));
    return;
  }

  const safeLimit = getSafeMemoryLimitBytes();
  if (file.size > safeLimit) {
    const ok = confirm(t('fileTooLargeConfirm', formatBytes(file.size), formatBytes(safeLimit)));
    if (!ok) return;
  }

  isProcessing = true;
  selectBtn.disabled = true;
  currentFileName = file.name;

  statusBox.classList.add('visible');
  statsBlock.style.display = 'none';
  downloadBtn.style.display = 'none';
  detailedStatsEl.style.display = 'none';
  setProgress(10, 'loadingFile');

  const arrayBuffer = await file.arrayBuffer();
  const uint8Array = new Uint8Array(arrayBuffer);

  worker.postMessage(
    { type: 'COMPRESS_PDF', bytes: uint8Array, mode: selectedMode },
    [uint8Array.buffer]
  );
}

selectBtn.addEventListener('click', (e) => {
  e.stopPropagation();
  if (!isProcessing) fileInput.click();
});

dropzone.addEventListener('click', () => {
  if (!selectBtn.disabled && !isProcessing) fileInput.click();
});

fileInput.addEventListener('change', (e) => {
  if (e.target.files.length > 0) {
    handleFile(e.target.files[0]);
    e.target.value = '';
  }
});

dropzone.addEventListener('dragover', (e) => {
  e.preventDefault();
  dropzone.classList.add('dragover');
});

dropzone.addEventListener('dragleave', () => {
  dropzone.classList.remove('dragover');
});

dropzone.addEventListener('drop', (e) => {
  e.preventDefault();
  dropzone.classList.remove('dragover');
  if (!selectBtn.disabled && !isProcessing && e.dataTransfer.files.length > 0) {
    handleFile(e.dataTransfer.files[0]);
  }
});
