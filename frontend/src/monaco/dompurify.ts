// Monaco imports its own copy of DOMPurify, which an npm override does not
// replace. vite.config.ts points this import to the npm package instead.
export const bundledDompurify = /^\.\/dompurify\/dompurify\.js$/;
