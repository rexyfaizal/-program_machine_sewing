import { computed, reactive, ref } from "vue";

import {
  getProcessStyleGccFilterOptions,
  getProcessStyleGccList,
} from "../api/machineApi";

const FILTER_STORAGE_KEY = "masterIeFilters:v1";

const emptyFilters = () => ({
  wo: "",
  style: "",
  buyer: "",
  mesin: "",
  proses: "",
  status: "all", // all | empty | filled
});

function readSavedFilters() {
  const base = emptyFilters();
  try {
    const raw = localStorage.getItem(FILTER_STORAGE_KEY);
    if (!raw) return base;
    const saved = JSON.parse(raw);
    for (const key of Object.keys(base)) {
      if (typeof saved?.[key] === "string") base[key] = saved[key];
    }
  } catch {
    // abaikan: localStorage tidak tersedia / JSON rusak
  }
  return base;
}

export function useProcessStyleGccLive() {
  const loading = ref(false);
  const errorMessage = ref("");
  const keyword = ref("");
  const rows = ref([]);
  const source = ref("gcc-live");
  const sourceMessage = ref("");
  const currentPage = ref(1);
  const pageSize = ref(20);
  const pagination = ref({
    total: 0,
    perPage: 20,
    currentPage: 1,
    lastPage: 1,
    from: 0,
    to: 0,
  });

  const filters = reactive(readSavedFilters());
  const filterOptions = ref({ wos: [], styles: [], buyers: [], mesins: [] });

  let searchTimer = null;
  let filterTimer = null;

  const totalRows = computed(() => Number(pagination.value.total || 0));
  const totalPages = computed(() => Math.max(1, Number(pagination.value.lastPage || 1)));
  const startIndex = computed(() => {
    const from = Number(pagination.value.from || 0);
    return from > 0 ? from - 1 : 0;
  });
  const endIndex = computed(() => Number(pagination.value.to || 0));

  const hasActiveFilters = computed(
    () =>
      Boolean(filters.wo || filters.style || filters.buyer || filters.mesin || filters.proses) ||
      filters.status !== "all"
  );

  const visiblePages = computed(() => {
    const pages = [];
    const total = totalPages.value;
    const current = currentPage.value;
    let start = Math.max(1, current - 2);
    let end = Math.min(total, current + 2);
    if (current <= 3) end = Math.min(total, 5);
    if (current >= total - 2) start = Math.max(1, total - 4);
    for (let i = start; i <= end; i++) pages.push(i);
    return pages;
  });

  function saveFilters() {
    try {
      localStorage.setItem(FILTER_STORAGE_KEY, JSON.stringify({ ...filters }));
    } catch {
      // abaikan
    }
  }

  async function loadRows() {
    loading.value = true;
    errorMessage.value = "";
    try {
      const data = await getProcessStyleGccList({
        page: currentPage.value,
        limit: pageSize.value,
        q: keyword.value,
        filters: { ...filters },
      });
      rows.value = Array.isArray(data?.rows) ? data.rows : [];
      source.value = String(data?.source || "gcc-live");
      sourceMessage.value = String(data?.message || "");
      const p = data?.pagination || {};
      pagination.value = {
        total: Number(p.total || 0),
        perPage: Number(p.perPage || pageSize.value),
        currentPage: Number(p.currentPage || currentPage.value),
        lastPage: Number(p.lastPage || 1),
        from: Number(p.from || 0),
        to: Number(p.to || 0),
      };
      currentPage.value = pagination.value.currentPage || 1;
    } catch (err) {
      rows.value = [];
      errorMessage.value = err?.message || "Gagal mengambil data Master IE dari GCC.";
    } finally {
      loading.value = false;
    }
  }

  async function loadFilterOptions() {
    try {
      const data = await getProcessStyleGccFilterOptions(filters.wo);
      filterOptions.value = {
        wos: Array.isArray(data?.wos) ? data.wos : [],
        styles: Array.isArray(data?.styles) ? data.styles : [],
        buyers: Array.isArray(data?.buyers) ? data.buyers : [],
        mesins: Array.isArray(data?.mesins) ? data.mesins : [],
      };
    } catch (err) {
      console.warn("Gagal load opsi filter Master IE:", err);
    }
  }

  function handleSearch() {
    if (searchTimer) clearTimeout(searchTimer);
    currentPage.value = 1;
    loadRows();
  }

  function scheduleSearch() {
    if (searchTimer) clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      currentPage.value = 1;
      loadRows();
    }, 350);
  }

  /** Dipanggil saat salah satu filter berubah (jeda 350 ms untuk ketikan). */
  function onFilterChange(changedKey = "") {
    saveFilters();
    if (filterTimer) clearTimeout(filterTimer);
    filterTimer = setTimeout(() => {
      currentPage.value = 1;
      loadRows();
      if (changedKey === "wo") loadFilterOptions();
    }, 350);
  }

  function setFilter(key, value) {
    if (!(key in filters)) return;
    filters[key] = String(value ?? "");
    onFilterChange(key);
  }

  function removeFilter(key) {
    if (!(key in filters)) return;
    filters[key] = key === "status" ? "all" : "";
    onFilterChange(key);
  }

  function resetFilters() {
    Object.assign(filters, emptyFilters());
    onFilterChange("wo");
  }

  function prevPage() {
    if (currentPage.value <= 1) return;
    currentPage.value -= 1;
    loadRows();
  }

  function nextPage() {
    if (currentPage.value >= totalPages.value) return;
    currentPage.value += 1;
    loadRows();
  }

  function goToPage(page) {
    const target = Number(page || 1);
    if (target < 1 || target > totalPages.value) return;
    currentPage.value = target;
    loadRows();
  }

  function cleanup() {
    if (searchTimer) clearTimeout(searchTimer);
    if (filterTimer) clearTimeout(filterTimer);
  }

  return {
    loading,
    errorMessage,
    keyword,
    rows,
    source,
    sourceMessage,
    currentPage,
    pageSize,
    pagination,
    totalRows,
    totalPages,
    startIndex,
    endIndex,
    visiblePages,
    filters,
    filterOptions,
    hasActiveFilters,
    loadRows,
    loadFilterOptions,
    setFilter,
    removeFilter,
    resetFilters,
    handleSearch,
    scheduleSearch,
    prevPage,
    nextPage,
    goToPage,
    cleanup,
  };
}
