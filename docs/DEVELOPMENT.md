# Desenvolvimento

## Ferramentas

- Rust e o target `wasm32-unknown-unknown`.
- Go.
- Node.js e npm.
- Moon.
- Linux com GTK 3, WebKitGTK 4.1 e `zenity`.

## Tarefas comuns

```sh
npm install --prefix apps/web
moon run :dev
```

`moon run :dev` compila o WASM, compila o sidecar Go e abre a janela desktop Tauri. Alternativas úteis:

```sh
./scripts/build-wasm.sh
npm run build --prefix apps/web
npm run desktop:dev --prefix apps/web
npm run desktop:build --prefix apps/web
```

O pacote AppImage fica em `target/release/bundle/appimage/` na raiz do workspace Rust.

## Organização por área

- UI e interação: `apps/web/src/`.
- Integração desktop e bundle: `apps/web/src-tauri/`.
- Lógica Rust reutilizável e WASM: `crates/notas-core/`.
- Persistência de arquivos e API: `services/api/`.
- Orquestração Moon: `moon.yml`, `apps/web/moon.yml` e `scripts/dev.sh`.

## Construção WASM

`scripts/build-wasm.sh` compila `notas-core` para `wasm32-unknown-unknown`, depois instala `notas_core.wasm` em `apps/web/public/wasm/`. O arquivo é gerado e não deve ser editado manualmente. `npm run build` executa esse passo antes do TypeScript e do Vite.

A interface carrega o WASM sob demanda, copia UTF-8 para a memória linear e invoca `notas_analyze`. O resultado contém palavras, diagramas e títulos Markdown. O módulo não depende de `wasm-bindgen`.

## Desktop

Tauri executa `npm run dev` para a interface durante o desenvolvimento. O script `desktop:dev` compila o serviço Go e passa seu caminho em `NOTAS_API_BIN`; no pacote, o binário é resolvido de `resources/notas-api`. A janela aguarda a porta local abrir antes de carregar o workspace.

Para a distribuição Linux, `desktop:build` cria o sidecar Go e o bundle AppImage. O AppImage é o formato previsto para uso em Arch/Omarchy.
