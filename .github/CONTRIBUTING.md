# Contribuindo / Contributing

## Português (Brasil)

Obrigado por contribuir com o Toph! Para mudanças maiores, abra uma issue primeiro para alinhar o escopo.

### Fluxo

1. Faça um fork e crie uma branch curta e descritiva.
2. Mantenha cada alteração focada e siga os padrões existentes na área modificada.
3. Atualize a documentação quando o comportamento, a configuração ou a interface mudar.
4. Antes de abrir o pull request, execute as verificações relevantes:

   ```sh
   cargo fmt --all -- --check
   cargo test --workspace
   (cd services/api && go test ./...)
   npm ci --prefix apps/web
   npm run build --prefix apps/web
   ```

5. Descreva o problema, a solução, como validou e inclua capturas de tela para mudanças visuais.

Não inclua segredos, dados pessoais, arquivos de workspace ou artefatos gerados. Novas dependências devem ter justificativa clara. Pull requests passam pela CI antes de serem integrados.

### Escopo

O Toph é uma aplicação desktop Linux com UI React/TypeScript, núcleo Rust/WASM e API Go. Consulte [`docs/DEVELOPMENT.md`](../docs/DEVELOPMENT.md) para a organização e os comandos do projeto.

## English

Thanks for contributing to Toph! For larger changes, open an issue first to align on scope.

### Workflow

1. Fork the repository and create a short, descriptive branch.
2. Keep each change focused and follow existing conventions in the area you modify.
3. Update documentation when behavior, configuration, or the interface changes.
4. Before opening a pull request, run the relevant checks:

   ```sh
   cargo fmt --all -- --check
   cargo test --workspace
   (cd services/api && go test ./...)
   npm ci --prefix apps/web
   npm run build --prefix apps/web
   ```

5. Explain the problem, your solution, and how you validated it. Include screenshots for visual changes.

Do not include secrets, personal data, workspace files, or generated artifacts. New dependencies need a clear justification. Pull requests must pass CI before they are merged.

### Scope

Toph is a Linux desktop app with a React/TypeScript UI, Rust/WASM core, and Go API. See [`docs/DEVELOPMENT.md`](../docs/DEVELOPMENT.md) for project structure and commands.
