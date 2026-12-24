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

#### Requisitos

O Toph é desenvolvido e distribuído para Linux. Para compilar e executar a versão desktop, instale:

- Rust estável e o alvo `wasm32-unknown-unknown`.
- Go na versão indicada em `services/api/go.mod`.
- Node.js e npm.
- Moon, usado para iniciar o fluxo desktop de desenvolvimento.
- GTK 3, WebKitGTK 4.1, bibliotecas de desenvolvimento do AppIndicator e librsvg.
- `zenity`, usado para escolher a pasta de notas.

No Arch Linux ou Omarchy, as dependências do sistema podem ser instaladas assim:

```sh
sudo pacman -S --needed base-devel curl file go gtk3 libayatana-appindicator librsvg nodejs npm openssl pkgconf rustup webkit2gtk-4.1 zenity
rustup default stable
rustup target add wasm32-unknown-unknown
```

Instale o Moon seguindo as instruções de [instalação do Moon](https://moonrepo.dev/docs/install). Confira se as ferramentas estão acessíveis:

```sh
rustc --version
cargo --version
go version
node --version
npm --version
moon --version
```

#### Preparar o repositório

Execute os comandos a partir da pasta raiz do clone. O usuário que fará o build precisa ter permissão de escrita no repositório, em `apps/web/node_modules` e em `.moon/cache`; evite instalar dependências ou rodar builds com `sudo`.

```sh
npm ci --prefix apps/web
```

Se o npm avisar que bloqueou o script de instalação do `esbuild`, aprove o script desse pacote e repita a instalação:

```sh
npm install-scripts approve esbuild
npm ci --prefix apps/web
```

#### Rodar no desktop para desenvolvimento

```sh
moon run :dev
```

O Moon compila o núcleo Rust para WebAssembly e a API Go, inicia o Vite e abre a janela Tauri. Na primeira execução, selecione uma pasta exclusiva para as notas. Essa escolha fica salva em `~/.config/notas/workspace.json`; os arquivos continuam como Markdown comum dentro da pasta selecionada.

Para encerrar, feche a janela do app ou use `Ctrl+C` no terminal. Para desenvolver apenas a interface no navegador, use `npm run dev --prefix apps/web`; esse modo não inicia a API Go. Para iniciar manualmente o modo desktop completo, use `npm run desktop:dev --prefix apps/web`.

#### Compilar e instalar o AppImage

Gere o pacote de produção na raiz do repositório:

```sh
npm run desktop:build --prefix apps/web
```

O AppImage será criado em `target/release/bundle/appimage/`. Para instalá-lo para o usuário atual e executar:

```sh
mkdir -p "$HOME/Applications"
cp target/release/bundle/appimage/*.AppImage "$HOME/Applications/Notas.AppImage"
chmod +x "$HOME/Applications/Notas.AppImage"
"$HOME/Applications/Notas.AppImage"
```

Na primeira abertura, escolha a pasta exclusiva que o app usará como workspace. Para abrir novamente, execute `~/Applications/Notas.AppImage`. A pasta escolhida pode ser alterada editando ou removendo `~/.config/notas/workspace.json` enquanto o app estiver fechado; na próxima abertura, o seletor de pasta será exibido novamente.

#### Pacotes da release 1.0.0

A release pai [`v1.0.0`](https://github.com/GabrielCazar/Toph/releases/tag/v1.0.0) publica os instaladores por plataforma como arquivos anexos:

| Plataforma | Versão filha | Arquivo e instalação |
| --- | --- | --- |
| Debian | 1.0.1 | Baixe o `.deb` e instale com `sudo apt install ./Toph-1.0.1-debian-amd64.deb`. |
| Ubuntu | 1.0.2 | Baixe o `.deb` e instale com `sudo apt install ./Toph-1.0.2-ubuntu-amd64.deb`. |
| AlmaLinux 10 | 1.0.3 | Baixe o `.rpm` e instale com `sudo dnf install ./Toph-1.0.3-alma10-x86_64.rpm`. |
| Arch Linux | 1.0.4 | Baixe o pacote e instale com `sudo pacman -U ./Toph-1.0.4-arch-x86_64.pkg.tar.zst`. |
| Windows 64 bits | 1.0.5 | Execute `Toph-1.0.5-windows-x64-setup.exe`. |
| Windows 32 bits | 1.0.6 | Execute `Toph-1.0.6-windows-x86-setup.exe`. |

Os pacotes são filhos da versão pai `1.0.0`; cada um traz sua versão própria nos metadados do instalador.

#### Solução rápida de problemas

- **`EACCES` ou `Permission denied` em `node_modules` ou `.moon/cache`:** confira o proprietário com `stat -c '%U:%G %n' apps/web/node_modules .moon`. Se os arquivos forem de `root`, devolva o checkout ao usuário normal com `sudo chown -R "$USER":"$(id -gn)" .` na raiz do repositório. Não use `sudo` para `npm ci`, Moon ou os builds.
- **`moon: command not found`:** instale o Moon e abra um terminal novo, ou atualize o `PATH` conforme as instruções oficiais.
- **Erro de WebKitGTK/GTK ao iniciar ou compilar:** instale as bibliotecas de desenvolvimento correspondentes à sua distribuição, incluindo WebKitGTK 4.1.
- **O workspace não pode ser atualizado ou encontrado:** confirme que a pasta escolhida está montada e acessível. Se ela estiver em um disco, compartilhamento ou vault desconectado, conecte-o novamente ou selecione outra pasta disponível.
- **O AppImage não inicia:** confirme que ele está executável (`chmod +x`) e que as dependências gráficas do sistema estão instaladas.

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

Toph is developed and distributed for Linux. To build and run the desktop app, install:

- Stable Rust and the `wasm32-unknown-unknown` target.
- Go at the version specified in `services/api/go.mod`.
- Node.js and npm.
- Moon, which starts the desktop development workflow.
- GTK 3, WebKitGTK 4.1, AppIndicator development libraries, and librsvg.
- `zenity`, which opens the folder picker for your notes.

On Arch Linux or Omarchy, install the system dependencies with:

```sh
sudo pacman -S --needed base-devel curl file go gtk3 libayatana-appindicator librsvg nodejs npm openssl pkgconf rustup webkit2gtk-4.1 zenity
rustup default stable
rustup target add wasm32-unknown-unknown
```

Install Moon using its [installation instructions](https://moonrepo.dev/docs/install). Check that the tools are available:

```sh
rustc --version
cargo --version
go version
node --version
npm --version
moon --version
```

#### Prepare the repository

Run these commands from the root of your clone. Your build user needs write access to the repository, `apps/web/node_modules`, and `.moon/cache`. Do not install dependencies or run builds with `sudo`.

```sh
npm ci --prefix apps/web
```

If npm reports that it blocked the `esbuild` install script, Vite may still work with the binary provided for your platform. If Vite fails with an `esbuild` error, approve that package's script and reinstall:

```sh
npm install-scripts approve esbuild
npm ci --prefix apps/web
```

#### Run the desktop development app

```sh
moon run :dev
```

Moon compiles the Rust core to WebAssembly and the Go API, starts Vite, and opens the Tauri window. On first launch, choose a dedicated folder for your notes. The selection is saved in `~/.config/notas/workspace.json`; your notes remain Markdown files in that folder.

Close the app window or press `Ctrl+C` in the terminal to stop it. To develop only the UI in a browser, run `npm run dev --prefix apps/web`; this mode does not start the Go API. To start the full desktop mode manually, run `npm run desktop:dev --prefix apps/web`.

#### Build and install the AppImage

Build the production package from the repository root:

```sh
npm run desktop:build --prefix apps/web
```

The AppImage is created in `target/release/bundle/appimage/`. Install it for your user and run it:

```sh
mkdir -p "$HOME/Applications"
cp target/release/bundle/appimage/*.AppImage "$HOME/Applications/Notas.AppImage"
chmod +x "$HOME/Applications/Notas.AppImage"
"$HOME/Applications/Notas.AppImage"
```

On first launch, choose the dedicated folder the app will use as its workspace. To open it again, run `~/Applications/Notas.AppImage`. To choose a different folder, edit or remove `~/.config/notas/workspace.json` while the app is closed; the folder picker appears next time.

#### Packages in release 1.0.0

The parent release [`v1.0.0`](https://github.com/GabrielCazar/Toph/releases/tag/v1.0.0) publishes platform installers as downloadable assets:

| Platform | Child version | File and installation |
| --- | --- | --- |
| Debian | 1.0.1 | Download the `.deb` and install it with `sudo apt install ./Toph-1.0.1-debian-amd64.deb`. |
| Ubuntu | 1.0.2 | Download the `.deb` and install it with `sudo apt install ./Toph-1.0.2-ubuntu-amd64.deb`. |
| AlmaLinux 10 | 1.0.3 | Download the `.rpm` and install it with `sudo dnf install ./Toph-1.0.3-alma10-x86_64.rpm`. |
| Arch Linux | 1.0.4 | Download the package and install it with `sudo pacman -U ./Toph-1.0.4-arch-x86_64.pkg.tar.zst`. |
| Windows 64-bit | 1.0.5 | Run `Toph-1.0.5-windows-x64-setup.exe`. |
| Windows 32-bit | 1.0.6 | Run `Toph-1.0.6-windows-x86-setup.exe`. |

These packages are children of parent version `1.0.0`; each installer carries its own version metadata.

#### Troubleshooting

- **`EACCES` or `Permission denied` under `node_modules` or `.moon/cache`:** check ownership with `stat -c '%U:%G %n' apps/web/node_modules .moon`. If the files belong to `root`, restore ownership to your normal user with `sudo chown -R "$USER":"$(id -gn)" .` from the repository root. Do not use `sudo` for `npm ci`, Moon, or builds.
- **`moon: command not found`:** install Moon and open a new terminal, or update `PATH` as described in its official instructions.
- **GTK or WebKitGTK build/startup errors:** install the development libraries required by your distribution, including WebKitGTK 4.1.
- **The workspace cannot be found or refreshed:** make sure the selected folder is mounted and accessible. If it is on a disconnected drive, share, or vault, reconnect it or choose another available folder.
- **The AppImage does not start:** make sure it is executable (`chmod +x`) and the system graphics dependencies are installed.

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
