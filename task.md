# Task.md — Gerador de Senhas

## Estrutura do Projeto

passgen/
├── go.mod
├── main.go
└── internal/
    ├── cmd/
    │   ├── root.go
    │   └── generate.go
    └── generator/
        └── generator.go

## Struct Principal

type Options struct {
    Length  int
    Count   int
    Upper   bool
    Lower   bool
    Digits  bool
    Symbols bool
}

## Comando

`gen generate` (ou alias `gen`)
Flags:
  -l, --length  int  Tamanho da senha (default: 16)
  -c, --count   int  Quantidade de senhas (default: 1)
  --upper            Incluir letras maiúsculas
  --lower            Incluir letras minúsculas
  --digits           Incluir números
  --symbols          Incluir símbolos

Comportamento padrão (nenhum charset selecionado): usa todos

## Funções em generator.go

- `Build(opts Options) (string, error)` — monta o charset e gera uma senha
- `buildCharset(opts Options) string` — concatena os chars conforme as flags

## Checklist

- [ ] go.mod + dependência do Cobra
- [ ] main.go com rootCmd e generateCmd
- [ ] internal/generator/generator.go com Build() e buildCharset()
- [ ] Validação: length < 1 ou count < 1 retorna erro
- [ ] Validação: charset vazio não pode acontecer (fallback pra todos)
- [ ] Loop de count gerando e imprimindo uma senha por linha
