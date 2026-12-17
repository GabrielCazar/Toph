# API local

Base URL: `http://127.0.0.1:8080/api`. O serviço Go é iniciado pela aplicação desktop e encerrado quando a janela fecha.

| Método | Rota | Uso |
| --- | --- | --- |
| `GET` | `/health` | Estado do serviço. |
| `GET` | `/workspace` | Pasta selecionada, nome e caminho. |
| `POST` | `/workspace/select` | Seleciona uma pasta existente (`{"path":"/caminho"}`). |
| `POST` | `/workspace/choose` | Abre o seletor de diretórios do Linux. |
| `GET` | `/notes` | Lista recursivamente as notas Markdown. |
| `GET` / `PUT` | `/notes/{id}` | Lê ou grava uma nota; o corpo PUT contém `{"content":"..."}`. |
| `GET` | `/folders` | Lista diretórios relativos ao workspace. |
| `PUT` | `/folders/{id}` | Cria um diretório, incluindo pais necessários. |
| `POST` | `/items/copy` | Copia nota ou pasta (`kind`, `source`, `destination`). |
| `POST` | `/items/move` | Move ou renomeia nota ou pasta. |

IDs são caminhos relativos ao workspace, com `/` como separador. O serviço rejeita caminhos que escapam da raiz. Respostas de erro usam códigos HTTP apropriados; destinos existentes não são sobrescritos.
