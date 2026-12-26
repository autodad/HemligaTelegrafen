// i18n.js – översätter texterna. Nyckeln är den svenska texten; saknas den i
// översättningen (lang/<kod>/texts.json) visas svenskan.
import { texts } from './lang.js';

// {0}, {1} … byts mot args, så att ett språk kan ha en annan ordföljd.
export const t = (text, ...args) => (texts[text] || text).replace(/\{(\d)\}/g, (all, i) => (i in args ? args[i] : all));
