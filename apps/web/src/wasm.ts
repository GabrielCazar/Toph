type CoreExports = WebAssembly.Exports & {
  memory: WebAssembly.Memory;
  notas_alloc: (length: number) => number;
  notas_free: (pointer: number, length: number) => void;
  notas_analyze: (pointer: number, length: number) => bigint;
};

export type MarkdownAnalysis = { words: number; diagrams: number; headings: number };

let corePromise: Promise<CoreExports> | undefined;

async function loadCore(): Promise<CoreExports> {
  if (!corePromise) {
    corePromise = fetch(`${import.meta.env.BASE_URL}wasm/notas_core.wasm`)
      .then(async (response) => {
        if (!response.ok) throw new Error(`WASM load failed: ${response.status}`);
        const { instance } = await WebAssembly.instantiate(await response.arrayBuffer());
        return instance.exports as CoreExports;
      });
  }
  return corePromise;
}

export async function analyzeMarkdown(markdown: string): Promise<MarkdownAnalysis> {
  const core = await loadCore();
  const input = new TextEncoder().encode(markdown);
  const inputPointer = core.notas_alloc(input.length);
  new Uint8Array(core.memory.buffer, inputPointer, input.length).set(input);
  const packed = core.notas_analyze(inputPointer, input.length);
  core.notas_free(inputPointer, input.length);

  const outputPointer = Number((packed >> 32n) & 0xffff_ffffn);
  const outputLength = Number(packed & 0xffff_ffffn);
  const output = new Uint8Array(core.memory.buffer, outputPointer, outputLength);
  const result = JSON.parse(new TextDecoder().decode(output)) as MarkdownAnalysis;
  core.notas_free(outputPointer, outputLength);
  return result;
}
