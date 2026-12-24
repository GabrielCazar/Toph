<div align="center">
  <img src="docs/brand/toph-mark.svg" width="112" height="112" alt="Toph logo / Marca do Toph" />
  <h1>Toph</h1>
  <p><strong>Uma base de conhecimento desktop para Linux.</strong></p>
  <p>Escreva em Markdown. Organize como pensa. Conecte ideias com diagramas e gráficos.</p>

  <a href="https://github.com/GabrielCazar/Toph/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/GabrielCazar/Toph/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="Licença GPL-3.0" src="https://img.shields.io/badge/licença-GPL--3.0-orange.svg"></a>
  <img alt="Plataforma Linux" src="https://img.shields.io/badge/plataforma-Linux-1793D1?logo=linux&logoColor=white">
  <img alt="Rust + WebAssembly" src="https://img.shields.io/badge/core-Rust%20%2B%20WASM-d99c66?logo=rust&logoColor=white">
  <img alt="Go" src="https://img.shields.io/badge/API-Go-00ADD8?logo=go&logoColor=white">
  <img alt="React + TypeScript" src="https://img.shields.io/badge/UI-React%20%2B%20TypeScript-3178C6?logo=typescript&logoColor=white">

  <p>
    <a href="#começar">🚀 Começar</a> ·
    <a href="#recursos">✨ Recursos</a> ·
    <a href="#arquitetura">🏗️ Arquitetura</a> ·
    <a href="docs/DEVELOPMENT.md">🧑‍💻 Desenvolvimento</a> ·
    <a href="docs/API.md">📚 API</a>
  </p>
  <p><a href="#english">Read this in English ↓</a></p>
</div>

---

## Português (Brasil)

> **Toph** é o repositório e nome do projeto. **Notas** é o nome da aplicação desktop. O projeto está em desenvolvimento ativo.

### ✨ Recursos

| Área | O que você encontra |
| --- | --- |
| **Seu workspace** | Escolha uma pasta local; suas notas continuam sendo arquivos `.md` organizados no disco. |
| **Conhecimento em árvore** | Pastas aninhadas, busca, menu de contexto e navegação que preserva a hierarquia. |
| **Edição visual** | Editor Markdown com realce de sintaxe, modo de visualização e atalhos de copiar, colar e recortar. |
| **Organização com mouse** | Arraste notas e pastas; copie, recorte, cole, duplique e renomeie pelo menu de contexto. |
| **Objetos para suas notas** | Insira Mermaid, fluxogramas, mapas mentais, diagramas de sequência, gráficos, treemaps e tabelas. |
| **Mapa automático** | `index.main` representa a árvore do workspace e acompanha alterações feitas no app ou nos arquivos. |
| **Desktop Linux** | Janela nativa Tauri, com o serviço local Go encerrado junto com o app. |
| **Análise rápida** | O núcleo Rust em WebAssembly calcula palavras, diagramas e títulos enquanto você escreve. |

### 🚀 Começar

#### Pré-requisitos

- Linux com WebKitGTK 4.1, GTK 3, Node.js, Go e Rust.
- O alvo `wasm32-unknown-unknown` do Rust.
- `zenity` para abrir o seletor de pastas do sistema.

No Arch Linux/Omarchy, instale as dependências de desenvolvimento pelo gerenciador de pacotes da sua distribuição. O app salva a pasta escolhida em `~/.config/notas/workspace.json`.

#### Abrir em modo desktop

```sh
npm ci --prefix apps/web
moon run :dev
```

O Moon compila o núcleo WASM e o serviço Go, depois abre a aplicação desktop. Na primeira abertura, escolha uma pasta exclusiva para o workspace. A escolha fica salva entre execuções.

Para executar a interface no navegador durante o desenvolvimento, use `npm run dev --prefix apps/web`. O modo desktop completo, com API local iniciada pelo app, é `npm run desktop:dev --prefix apps/web`.

<details>
  <summary><strong>📦 Gerar um pacote AppImage</strong></summary>

  ```sh
  npm run desktop:build --prefix apps/web
  ```

  O pacote é gerado em `target/release/bundle/appimage/` na raiz do workspace Rust.
</details>

### 📊 Diagramas e gráficos

Abra uma nota e escolha **Inserir objeto**. O menu adiciona um modelo editável para cada tipo. O conteúdo continua sendo Markdown e pode ser renderizado em qualquer editor compatível.

```mermaid
flowchart LR
  Ideia --> Nota
  Nota --> Mermaid
  Nota --> Gráfico
  Nota --> Treemap
```

Os gráficos usam opções ECharts dentro de blocos `chart`; os diagramas usam blocos Mermaid. A pré-visualização renderiza ambos.

### ⌨️ Atalhos e ações

| Ação | Como |
| --- | --- |
| Copiar, recortar e colar texto | `Ctrl+C`, `Ctrl+X`, `Ctrl+V` no editor |
| Copiar, recortar e colar nota | Selecione na árvore e use os mesmos atalhos ou o menu de contexto |
| Mover nota ou pasta | Arraste para a pasta de destino |
| Renomear ou duplicar | Clique com o botão direito no item |
| Alternar visualização | Botão **Visualizar / Editar** |
| Criar em uma pasta | Selecione a pasta e use **Nova nota** ou **Nova pasta** |

### 🗂️ Arquivos locais

- As notas são Markdown comum dentro da pasta escolhida.
- As pastas criadas no app são diretórios reais no workspace.
- `index.main` é um mapa legível da árvore de arquivos, gerado na raiz do workspace e atualizado quando ela muda.
- O estado do workspace fica em `~/.config/notas/workspace.json`; o conteúdo não é importado para um banco de dados.

### 🏗️ Arquitetura

```mermaid
flowchart TB
  User[Pessoa usuária] --> Desktop[Tauri · janela Linux]
  Desktop --> UI[TypeScript · React]
  UI --> WASM[Rust · WebAssembly]
  UI --> API[API Go · loopback]
  API --> Files[Workspace · arquivos Markdown]
  API --> Index[index.main · mapa automático]
```

Consulte [arquitetura detalhada](docs/ARCHITECTURE.md), [referência da API](docs/API.md) e [guia de desenvolvimento](docs/DEVELOPMENT.md).

### 🤝 Contribuir e obter ajuda

Leia [CONTRIBUTING.md](.github/CONTRIBUTING.md) antes de enviar uma alteração. Para relatar um problema, use os [modelos de issue](https://github.com/GabrielCazar/Toph/issues/new/choose). Consulte o [código de conduta](CODE_OF_CONDUCT.md), a [declaração de acessibilidade](ACCESSIBILITY.md) e a [política de segurança](.github/SECURITY.md).

### 📄 Licença

Toph é distribuído sob a GNU GPL versão 3.0. Consulte [`LICENSE`](LICENSE).

---

<a id="english"></a>

## English

> **Toph** is the repository and project name. **Notas** is the desktop application name. The project is under active development.

### ✨ Features

| Area | What you get |
| --- | --- |
| **Your workspace** | Choose a local folder; your notes remain ordinary `.md` files on disk. |
| **Tree-based knowledge** | Nested folders, search, context menus, and navigation that preserves hierarchy. |
| **Visual editing** | Markdown editor with syntax highlighting, preview mode, and copy, paste, and cut shortcuts. |
| **Mouse-based organization** | Drag notes and folders; copy, cut, paste, duplicate, and rename from the context menu. |
| **Objects for your notes** | Insert Mermaid, flowcharts, mind maps, sequence diagrams, charts, treemaps, and tables. |
| **Automatic map** | `index.main` represents the workspace tree and tracks changes made in the app or on disk. |
| **Linux desktop** | Native Tauri window; the local Go service shuts down with the app. |
| **Fast analysis** | The Rust core compiled to WebAssembly analyzes words, diagrams, and headings as you write. |

### 🚀 Getting started

#### Requirements

- Linux with WebKitGTK 4.1, GTK 3, Node.js, Go, and Rust.
- Rust target `wasm32-unknown-unknown`.
- `zenity` for the system folder picker.

On Arch Linux/Omarchy, install development dependencies with your distribution's package manager. The app stores the selected folder in `~/.config/notas/workspace.json`.

#### Run the desktop app

```sh
npm ci --prefix apps/web
moon run :dev
```

Moon builds the WASM core and Go service, then opens the desktop app. On first launch, choose a dedicated workspace folder. The selection is saved for future runs.

To run the UI in a browser during development, use `npm run dev --prefix apps/web`. The full desktop mode, with its local API started by the app, is `npm run desktop:dev --prefix apps/web`.

<details>
  <summary><strong>📦 Build an AppImage package</strong></summary>

  ```sh
  npm run desktop:build --prefix apps/web
  ```

  The package is created under `target/release/bundle/appimage/` at the Rust workspace root.
</details>

### 📊 Diagrams and charts

Open a note and choose **Insert object**. The menu adds an editable template for each type. Content remains Markdown and can be rendered in any compatible editor.

```mermaid
flowchart LR
  Idea --> Note
  Note --> Mermaid
  Note --> Chart
  Note --> Treemap
```

Charts use ECharts options inside `chart` blocks; diagrams use Mermaid blocks. Both are rendered in the preview.

### ⌨️ Shortcuts and actions

| Action | How |
| --- | --- |
| Copy, cut, and paste text | `Ctrl+C`, `Ctrl+X`, `Ctrl+V` in the editor |
| Copy, cut, and paste a note | Select it in the tree and use the same shortcuts or context menu |
| Move a note or folder | Drag it to the destination folder |
| Rename or duplicate | Right-click the item |
| Toggle preview | **Preview / Edit** button |
| Create inside a folder | Select the folder and choose **New note** or **New folder** |

### 🗂️ Local files

- Notes are regular Markdown files inside the selected folder.
- Folders created in the app are real directories in the workspace.
- `index.main` is a readable map of the file tree, generated at the workspace root and updated when it changes.
- Workspace state is stored in `~/.config/notas/workspace.json`; content is not imported into a database.

### 🏗️ Architecture

```mermaid
flowchart TB
  User[User] --> Desktop[Tauri · Linux window]
  Desktop --> UI[TypeScript · React]
  UI --> WASM[Rust · WebAssembly]
  UI --> API[Go API · loopback]
  API --> Files[Workspace · Markdown files]
  API --> Index[index.main · automatic map]
```

See the [detailed architecture](docs/ARCHITECTURE.md), [API reference](docs/API.md), and [development guide](docs/DEVELOPMENT.md).

### 🤝 Contributing and support

Read [CONTRIBUTING.md](.github/CONTRIBUTING.md) before submitting a change. To report a problem, use the [issue forms](https://github.com/GabrielCazar/Toph/issues/new/choose). See the [code of conduct](CODE_OF_CONDUCT.md), [accessibility statement](ACCESSIBILITY.md), and [security policy](.github/SECURITY.md).

### 📄 License

Toph is distributed under the GNU GPL version 3.0. See [`LICENSE`](LICENSE).
