// results-queue.js – kö för uppdragsresultat när servern är nere
// (offline-träning). Resultaten synkas i ordning när uppkopplingen
// är tillbaka, och ligger kvar i localStorage över omstart.
import { postJSON } from './config.js';

const KEY = 'ht.resultQueue';

function read() {
  try {
    const q = JSON.parse(localStorage.getItem(KEY) || '[]');
    return Array.isArray(q) ? q : [];
  } catch {
    return [];
  }
}

function write(q) {
  localStorage.setItem(KEY, JSON.stringify(q));
}

// queueResult lägger ett resultat sist i kön. Returnerar köns längd.
export function queueResult(result) {
  const q = read();
  q.push({ ...result, at: new Date().toISOString() });
  write(q);
  return q.length;
}

export function pendingCount() {
  return read().length;
}

// syncResults postar köade resultat i ordning. Nätverksfel avbryter
// (fortfarande offline – kön behålls); serverfel släpper posten (den
// skulle aldrig gå igenom). Returnerar antalet synkade.
export async function syncResults() {
  const q = read();
  let synced = 0;
  while (q.length) {
    try {
      await postJSON('/api/training/complete', q[0]);
      q.shift();
      write(q);
      synced++;
    } catch (err) {
      if (err && err.network) break;
      q.shift();
      write(q);
    }
  }
  return synced;
}
