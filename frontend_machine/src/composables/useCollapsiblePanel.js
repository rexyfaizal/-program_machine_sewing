import { ref, watch } from "vue";

const STORAGE_PREFIX = "masterIePanel:";

/**
 * State buka/tutup panel, disimpan di localStorage supaya tetap
 * sama setelah refresh halaman.
 */
export function useCollapsiblePanel(key, defaultOpen = true) {
  const storageKey = `${STORAGE_PREFIX}${key}`;

  function readInitial() {
    try {
      const saved = localStorage.getItem(storageKey);
      if (saved === "1") return true;
      if (saved === "0") return false;
    } catch {
      // abaikan: localStorage tidak tersedia
    }
    return defaultOpen;
  }

  const open = ref(readInitial());

  watch(open, (value) => {
    try {
      localStorage.setItem(storageKey, value ? "1" : "0");
    } catch {
      // abaikan
    }
  });

  function toggle() {
    open.value = !open.value;
  }

  return { open, toggle };
}
