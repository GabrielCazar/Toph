# Arquitetura

Toph é o projeto; Notas é a aplicação desktop. A interface é uma aplicação React/TypeScript exibida numa janela Tauri. O backend Go roda localmente e lê ou grava somente no workspace selecionado. O núcleo Rust é compilado para WebAssembly e carregado pela interface.

## Fluxo em execução

```mermaid
sequenceDiagram
  actor Pessoa
  participant Tauri as Tauri desktop
  participant UI as React / TypeScript
  participant WASM as Rust / WASM
  participant API as Go API
  participant FS as Workspace local

  Pessoa->>Tauri: Abre Notas
  Tauri->>API: Inicia o processo local
  UI->>WASM: Analisa o texto Markdown
  UI->>API: Lista notas e pastas
  API->>FS: Lê arquivos e index.main
  Pessoa->>UI: Edita uma nota
  UI->>API: Salva Markdown
  API->>FS: Atualiza a nota e o mapa
```

## Componentes

| Caminho | Responsabilidade |
| --- | --- |
| `apps/web/src` | Interface, árvore hierárquica, editor, menus, drag and drop e pré-visualização. |
| `apps/web/src-tauri` | Janela desktop Linux, ciclo de vida do processo Go e configuração do pacote AppImage. |
| `crates/notas-core` | Análise do Markdown, disponível como biblioteca Rust, CLI e ABI WebAssembly. |
| `services/api` | API HTTP local para workspace, notas, pastas, cópia, movimento e índice. |
| `scripts/build-wasm.sh` | Compila o núcleo Rust para WASM e copia o módulo para os assets da interface. |
| `scripts/dev.sh` | Inicia o fluxo de desenvolvimento desktop através do Moon. |

## Fronteiras

- A interface chama a API em `127.0.0.1:8080`.
- A API limita origens CORS à interface local e ao protocolo da janela Tauri.
- O diretório raiz não é fixo: a pessoa escolhe o workspace na primeira execução.
- `index.main` fica dentro do workspace escolhido e não é tratado como uma nota Markdown.
- O núcleo WASM recebe bytes UTF-8 do Markdown e devolve JSON com contagens; sua ABI é definida em `crates/notas-core/src/lib.rs`.
