<div align="center">
  <img src="docs/brand/toph-mark.svg" width="112" height="112" alt="Marca do Toph" />
  <h1>Toph</h1>
  <p><strong>Uma base de conhecimento desktop para Linux.</strong></p>
  <p>Escreva em Markdown. Organize como pensa. Conecte ideias com diagramas e gráficos.</p>

  <a href="https://github.com/GabrielCazar/Toph"><img alt="Repositório" src="https://img.shields.io/badge/GitHub-GabrielCazar%2FToph-222?logo=github"></a>
  <a href="LICENSE"><img alt="Licença GPL v3" src="https://img.shields.io/badge/licença-GPL--3.0-orange.svg"></a>
  <img alt="Linux desktop" src="https://img.shields.io/badge/plataforma-Linux-1793D1?logo=linux&logoColor=white">
  <img alt="Rust + WebAssembly" src="https://img.shields.io/badge/core-Rust%20%2B%20WASM-d99c66?logo=rust&logoColor=white">

  <p>
    <a href="#começar">Começar</a> ·
    <a href="#recursos">Recursos</a> ·
    <a href="#arquitetura">Arquitetura</a> ·
    <a href="docs/DEVELOPMENT.md">Desenvolvimento</a> ·
    <a href="docs/API.md">API</a>
  </p>
</div>

---

> **Toph** é o repositório e nome do projeto. **Notas** é o nome da aplicação desktop.
> O projeto está em desenvolvimento ativo.

## Recursos

| Área | O que você encontra |
| --- | --- |
| **Seu workspace** | Escolha uma pasta local; suas notas continuam sendo arquivos `.md` organizados no disco. |
| **Conhecimento em árvore** | Pastas aninhadas, busca, menu de contexto e navegação que preserva a hierarquia. |
| **Edição visual** | Editor Markdown com realce de sintaxe, modo de visualização e atalhos de copiar, colar e recortar. |
| **Organização com mouse** | Arraste notas e pastas para reorganizar; use o menu de contexto para copiar, recortar, colar, duplicar e renomear. |
| **Objetos para suas notas** | Insira Mermaid, fluxogramas, mapas mentais, diagramas de sequência, gráficos, treemaps e tabelas pelo menu. |
| **Mapa automático** | `index.main` representa a árvore do workspace e acompanha alterações feitas no app ou nos arquivos. |
| **Desktop Linux** | Janela nativa Tauri, com o serviço local Go encerrado junto com o app. |
| **Análise rápida** | O núcleo Rust em WebAssembly calcula palavras, diagramas e títulos enquanto você escreve. |

## Começar

### Pré-requisitos

- Linux com WebKitGTK 4.1, GTK 3, Node.js, Go e Rust.
- O alvo `wasm32-unknown-unknown` do Rust.
- `zenity` para abrir o seletor de pastas do sistema.

No Arch Linux/Omarchy, instale as dependências de desenvolvimento pelo gerenciador de pacotes da sua distribuição. O app salva a pasta escolhida em `~/.config/notas/workspace.json`.

### Abrir em modo desktop

```sh
npm install --prefix apps/web
moon run :dev
```

O Moon compila o núcleo WASM e o serviço Go, depois abre a aplicação desktop. Na primeira abertura, escolha uma pasta exclusiva para o workspace. A escolha fica salva entre execuções.

Para executar a interface no navegador durante o desenvolvimento, use `npm run dev --prefix apps/web`; o modo desktop completo, com API local iniciada pelo app, é `npm run desktop:dev --prefix apps/web`.

<details>
  <summary><strong>Gerar um pacote AppImage</strong></summary>

  ```sh
  npm run desktop:build --prefix apps/web
  ```

  O pacote é gerado em `target/release/bundle/appimage/` na raiz do workspace Rust.
</details>

## Inserir diagramas e gráficos

Abra uma nota e escolha **Inserir objeto**. O menu adiciona um modelo editável para cada tipo. O conteúdo continua sendo Markdown e pode ser renderizado em qualquer editor compatível.

```mermaid
flowchart LR
  Ideia --> Nota
  Nota --> Mermaid
  Nota --> Gráfico
  Nota --> Treemap
```

Os gráficos usam opções ECharts dentro de blocos `chart`; os diagramas usam blocos Mermaid. A pré-visualização renderiza ambos.

## Atalhos e ações

| Ação | Como |
| --- | --- |
| Copiar, recortar e colar texto | `Ctrl+C`, `Ctrl+X`, `Ctrl+V` no editor |
| Copiar, recortar e colar nota | Selecione na árvore e use os mesmos atalhos ou o menu de contexto |
| Mover nota ou pasta | Arraste para a pasta de destino |
| Renomear ou duplicar | Clique com o botão direito no item |
| Alternar visualização | Botão **Visualizar / Editar** |
| Criar em uma pasta | Selecione a pasta e use **Nova nota** ou **Nova pasta** |

## Arquivos locais

- As notas são Markdown comum dentro da pasta escolhida.
- As pastas criadas no app são diretórios reais no workspace.
- `index.main` é um mapa legível da árvore de arquivos, gerado na raiz do workspace. O serviço confere a estrutura periodicamente e o atualiza quando ela muda.
- O estado do workspace fica em `~/.config/notas/workspace.json`; o conteúdo não é importado para um banco de dados.

## Arquitetura

```mermaid
flowchart TB
  User[Pessoa usuária] --> Desktop[Tauri · janela Linux]
  Desktop --> UI[TypeScript · React]
  UI --> WASM[Rust · WebAssembly]
  UI --> API[API Go · loopback]
  API --> Files[Workspace · arquivos Markdown]
  API --> Index[index.main · mapa automático]
```

Veja [a arquitetura detalhada](docs/ARCHITECTURE.md), [a referência da API](docs/API.md) e o [guia de desenvolvimento](docs/DEVELOPMENT.md).

## Licença

Toph é distribuído sob a GNU GPL versão 3.0. Consulte [`LICENSE`](LICENSE).
