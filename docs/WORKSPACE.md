# Workspace e arquivos

## Seleção

Na primeira abertura, escolha uma pasta pelo seletor Linux ou informe um caminho existente. Toph guarda a seleção em `~/.config/notas/workspace.json`. O app pode usar outra pasta pelo menu com o nome do workspace, sem mover os arquivos existentes.

Cada nota é salva como `<workspace>/<pastas>/<nome>.md`. A árvore da interface espelha os diretórios e mantém as notas dentro da pasta em que foram criadas.

## Operações da árvore

- **Arrastar e soltar** move notas ou pastas para outro destino.
- O menu do botão direito cria notas e subpastas, copia, recorta, cola, duplica e renomeia itens.
- Colar uma cópia com o mesmo nome cria um nome alternativo, sem substituir o original.
- Copiar uma pasta preserva seus arquivos e subpastas.
- `Ctrl+C`, `Ctrl+X` e `Ctrl+V` atuam na nota selecionada quando o foco não está em um campo de texto ou no editor.

## `index.main`

O app cria um arquivo `index.main` na raiz do workspace. Ele é um mapa em texto simples com a hierarquia completa de diretórios e arquivos. O serviço recalcula a árvore a cada três segundos e também após operações feitas pelo app; o arquivo só é regravado se a estrutura mudou.

Esse mapa é gerado automaticamente. As notas continuam sendo os arquivos Markdown originais.

## API

O serviço está limitado a `127.0.0.1:8080`. Para endpoints e exemplos, consulte [API.md](API.md).
