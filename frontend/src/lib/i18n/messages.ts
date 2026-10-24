// UI messages for both locales. The `en` object is typed as
// `Messages` (the shape of `es`) so the compiler enforces that both
// locales stay in sync.

export type Locale = 'es' | 'en';

const es = {
  app: {
    name: 'pdfutils',
    tagline: 'Tus PDFs, procesados 100 % en tu equipo.',
  },
  common: {
    back: 'Volver',
    comingSoon: 'Próximamente',
    chooseFiles: 'Elegir archivos',
    dropHere: 'Suelta aquí tus PDFs',
    dropHint: 'o pulsa para elegirlos',
    clear: 'Quitar todos',
    removeFile: 'Quitar',
    selectedFiles: (n: number) =>
      n === 1 ? '1 archivo seleccionado' : `${n} archivos seleccionados`,
    rejectedFiles: (n: number) =>
      n === 1 ? 'Se ignoró 1 archivo por su tipo' : `Se ignoraron ${n} archivos por su tipo`,
    toggleTheme: 'Cambiar tema',
    themeLight: 'Tema claro',
    themeDark: 'Tema oscuro',
    themeAuto: 'Tema automático',
    toggleLanguage: 'Cambiar idioma',
  },
  categories: {
    organize: 'Organizar',
    optimize: 'Optimizar',
    convert: 'Convertir',
  },
  tools: {
    merge: {
      name: 'Unir PDF',
      desc: 'Combina varios PDF en uno',
      action: 'Unir',
    },
    split: {
      name: 'Dividir PDF',
      desc: 'Separa un PDF en varios archivos',
      action: 'Dividir',
    },
    organize: {
      name: 'Organizar páginas',
      desc: 'Reordena y elimina páginas',
      action: 'Guardar',
    },
    rotate: {
      name: 'Rotar PDF',
      desc: 'Gira todas o algunas páginas',
      action: 'Rotar',
    },
    compress: {
      name: 'Comprimir PDF',
      desc: 'Reduce el tamaño del archivo',
      action: 'Comprimir',
    },
    images: {
      name: 'PDF ↔ imágenes',
      desc: 'Convierte entre PDF y JPG/PNG',
      action: 'Convertir',
    },
  },
  tool: {
    filesTitle: 'Archivos',
    optionsTitle: 'Opciones',
    optionsPlaceholder: 'Las opciones de esta herramienta llegarán con el MVP.',
    unknown: 'Herramienta no encontrada.',
  },
};

export type Messages = typeof es;

type Leaves<T, P extends string = ''> = T extends (...args: never[]) => unknown
  ? never
  : T extends object
    ? { [K in keyof T & string]: Leaves<T[K], P extends '' ? K : `${P}.${K}`> }[keyof T & string]
    : P;

/** Dot path to a plain string message, e.g. 'tools.merge.name'. */
export type MessageKey = Leaves<Messages>;

/** Endonym of each locale, always shown in its own language. */
export const localeNames: Record<Locale, string> = {
  es: 'Español',
  en: 'English',
};

const en: Messages = {
  app: {
    name: 'pdfutils',
    tagline: 'Your PDFs, processed 100 % on your machine.',
  },
  common: {
    back: 'Back',
    comingSoon: 'Coming soon',
    chooseFiles: 'Choose files',
    dropHere: 'Drop your PDFs here',
    dropHint: 'or click to browse',
    clear: 'Remove all',
    removeFile: 'Remove',
    selectedFiles: (n: number) => (n === 1 ? '1 file selected' : `${n} files selected`),
    rejectedFiles: (n: number) =>
      n === 1 ? '1 file was ignored due to its type' : `${n} files were ignored due to their type`,
    toggleTheme: 'Change theme',
    themeLight: 'Light theme',
    themeDark: 'Dark theme',
    themeAuto: 'Automatic theme',
    toggleLanguage: 'Change language',
  },
  categories: {
    organize: 'Organize',
    optimize: 'Optimize',
    convert: 'Convert',
  },
  tools: {
    merge: {
      name: 'Merge PDF',
      desc: 'Combine several PDFs into one',
      action: 'Merge',
    },
    split: {
      name: 'Split PDF',
      desc: 'Split one PDF into several files',
      action: 'Split',
    },
    organize: {
      name: 'Organize pages',
      desc: 'Reorder and remove pages',
      action: 'Save',
    },
    rotate: {
      name: 'Rotate PDF',
      desc: 'Turn all or selected pages',
      action: 'Rotate',
    },
    compress: {
      name: 'Compress PDF',
      desc: 'Reduce the file size',
      action: 'Compress',
    },
    images: {
      name: 'PDF ↔ images',
      desc: 'Convert between PDF and JPG/PNG',
      action: 'Convert',
    },
  },
  tool: {
    filesTitle: 'Files',
    optionsTitle: 'Options',
    optionsPlaceholder: "This tool's options arrive with the MVP.",
    unknown: 'Tool not found.',
  },
};

export const messages: Record<Locale, Messages> = { es, en };
