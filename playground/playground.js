"use strict";

const source = document.getElementById("source");
const input = document.getElementById("input");
const output = document.getElementById("output");
const value = document.getElementById("value");
const error = document.getElementById("error");
const status = document.getElementById("status");
const runButton = document.getElementById("run");
const clearButton = document.getElementById("clear");

const defaultSource = `fungsi faktorial(n: number) {
  jika n <= 1 {
    kembalikan 1
  }
  kembalikan n * faktorial(n - 1)
}

simpan nilai = [10, 20, 30]
nilai.ganti(1, 25)
simpan fakt = faktorial(5)

tampilkan("Halo, Basa!")
tampilkan("Faktorial 5: {fakt}")
tampilkan(nilai)
`;

let ready = false;
let runtimeFailed = false;

source.value = defaultSource;

function setStatus(text) {
  status.textContent = text;
}

function showError(text) {
  error.textContent = text;
  error.classList.add("visible");
}

function clearError() {
  error.textContent = "";
  error.classList.remove("visible");
}

function clearOutput() {
  if (!ready) {
    return;
  }

  output.textContent = "";
  value.textContent = "";
  clearError();
  setStatus("Siap");
}

async function fetchAsset(url) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 10000);

  try {
    return await fetch(url, { cache: "no-store", signal: controller.signal });
  } finally {
    clearTimeout(timer);
  }
}

function waitForRuntime() {
  return new Promise((resolve, reject) => {
    const started = performance.now();

    const check = () => {
      if (typeof window.basaRun === "function") {
        resolve();
        return;
      }

      if (performance.now() - started > 10000) {
        reject(new Error("Runtime Basa tidak siap."));
        return;
      }

      setTimeout(check, 25);
    };

    check();
  });
}

async function loadRuntime() {
  if (typeof Go !== "function") {
    throw new Error("wasm_exec.js tidak ditemukan.");
  }

  const go = new Go();
  const response = await fetchAsset("basa.wasm");

  if (!response.ok) {
    throw new Error("basa.wasm tidak ditemukan. Jalankan scripts/build_playground.py.");
  }

  let instance;

  try {
    const result = await WebAssembly.instantiateStreaming(response, go.importObject);
    instance = result.instance;
  } catch {
    const fallback = await fetchAsset("basa.wasm");
    const bytes = await fallback.arrayBuffer();
    const result = await WebAssembly.instantiate(bytes, go.importObject);
    instance = result.instance;
  }

  go.run(instance).catch((caught) => {
    runtimeFailed = true;
    ready = false;
    runButton.disabled = true;
    showError(caught instanceof Error ? caught.message : String(caught));
    setStatus("Gagal memuat");
  });

  await waitForRuntime();
}

async function runProgram() {
  if (!ready) {
    return;
  }

  runButton.disabled = true;
  setStatus("Menjalankan...");
  clearError();
  output.textContent = "";
  value.textContent = "";

  await new Promise((resolve) => requestAnimationFrame(resolve));

  const started = performance.now();

  try {
    const result = window.basaRun(source.value, input.value);
    output.textContent = result.output || "";

    if (result.value !== undefined) {
      value.textContent = "Nilai: " + result.value;
    }

    if (result.error) {
      showError(result.diagnostic || result.error);
      setStatus("Gagal (" + (result.kind || "runtime") + ")");
      return;
    }

    setStatus("Selesai dalam " + Math.round(performance.now() - started) + " ms");
  } catch (caught) {
    showError(caught instanceof Error ? caught.message : String(caught));
    setStatus("Gagal");
  } finally {
    runButton.disabled = false;
  }
}

runButton.addEventListener("click", runProgram);
clearButton.addEventListener("click", clearOutput);

for (const editor of [source, input]) {
  editor.addEventListener("keydown", (event) => {
    if (event.ctrlKey && event.key === "Enter") {
      event.preventDefault();
      runProgram();
    }
  });
}

loadRuntime()
  .then(() => {
    if (runtimeFailed) {
      return;
    }

    ready = true;
    runButton.disabled = false;
    setStatus("Siap");
  })
  .catch((caught) => {
    showError(caught instanceof Error ? caught.message : String(caught));
    setStatus("Gagal memuat");
  });
