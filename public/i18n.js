const I18N = {
  ru: {
    engineLoading: '⏳ Загрузка WASM-ядра...',
    engineReady: '🔒 100% локально в браузере',
    onlyPdf: 'Пожалуйста, выберите файл в формате PDF.',
    fileTooLargeConfirm: (sizeStr, limitStr) =>
      `Файл весит ${sizeStr}. На вашем устройстве безопасный лимит для обработки в браузере — около ${limitStr}. Продолжить? (Вкладка может закрыться при нехватке памяти)`,
    stages: {
      loadingFile: 'Чтение файла в память...',
      reading: 'Передача в WASM-модуль...',
      optimizing: 'Оптимизация структуры и метаданных...',
      packing: 'Сборка сжатого PDF...',
      done: '✅ Готово! Метаданные очищены, структура оптимизирована.',
    },
    optimized: 'Оптимизировано',
    sizes: ['Б', 'КБ', 'МБ', 'ГБ'],
    errors: {
      WASM_NOT_READY: 'WASM движок еще загружается',
      NO_FILE: 'Файл не передан',
      PROCESS_FAILED: 'Ошибка обработки PDF',
      UNKNOWN: 'Неизвестная ошибка',
    },
  },
  en: {
    engineLoading: '⏳ Loading WASM core...',
    engineReady: '🔒 100% local in your browser',
    onlyPdf: 'Please select a PDF file.',
    fileTooLargeConfirm: (sizeStr, limitStr) =>
      `This file is ${sizeStr}. The safe in-browser limit for your device is around ${limitStr}. Continue anyway? (The tab may crash if memory runs out)`,
    stages: {
      loadingFile: 'Reading file into memory...',
      reading: 'Passing data to WASM core...',
      optimizing: 'Optimizing structure and metadata...',
      packing: 'Building compressed PDF...',
      done: '✅ Done! Metadata stripped, structure optimized.',
    },
    optimized: 'Optimized',
    sizes: ['B', 'KB', 'MB', 'GB'],
    errors: {
      WASM_NOT_READY: 'WASM engine is still loading',
      NO_FILE: 'No file provided',
      PROCESS_FAILED: 'Failed to process PDF',
      UNKNOWN: 'Unknown error',
    },
  },
};

function detectLang() {
  if (window.location.pathname.startsWith('/en')) return 'en';
  const htmlLang = document.documentElement.lang?.toLowerCase();
  return htmlLang && htmlLang.startsWith('en') ? 'en' : 'ru';
}

const currentLang = detectLang();

function t(key, ...args) {
  const dict = I18N[currentLang] || I18N.ru;
  const entry = dict[key] ?? I18N.ru[key];
  return typeof entry === 'function' ? entry(...args) : entry;
}

function tStage(stage) {
  const dict = I18N[currentLang] || I18N.ru;
  return dict.stages?.[stage] || I18N.ru.stages?.[stage] || '';
}

function tError(code, details = '') {
  const dict = I18N[currentLang] || I18N.ru;
  const msg = dict.errors?.[code] || I18N.ru.errors[code] || dict.errors.UNKNOWN;
  return details ? `${msg}: ${details}` : msg;
}
