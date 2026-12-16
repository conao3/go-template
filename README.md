<p align="center"><img src="docs/assets/banner.png" alt="go-template: A small CLI that renders Go templates with Sprig functions and YAML parameters" width="880"></p>
<p align="center"><strong>A small CLI that renders Go templates with Sprig functions and YAML parameters</strong></p>
<p align="center"><a href="LICENSE"><img src="https://img.shields.io/github/license/conao3/go-template" alt="License"></a> <a href="https://github.com/conao3/go-template/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-template?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#features">Features</a> | <a href="#installation">Installation</a> | <a href="#usage">Usage</a> | <a href="#license">License</a></p>
<h1>go-template</h1>

A lightweight CLI tool for rendering templates using Go's text/template engine with Sprig functions.

## Features

- Process templates from files or standard input
- Inject parameters from YAML files
- Full support for [Sprig](https://masterminds.github.io/sprig/) template functions
- Simple, focused interface

## Installation

```sh
go install github.com/conao3/go-template@latest
```

Or build from source:

```sh
git clone https://github.com/conao3/go-template.git
cd go-template
go install .
```

## Usage

```sh
go-template [-i <template-file>] [-p <params-file>] [--strict] [--execute <name>]
```

### Options

| Flag | Description |
|------|-------------|
| `-i, --input` | Input template file. Omit this flag or use `-` to read from stdin. |
| `-p, --param` | YAML file containing template parameters. Mappings, lists, and scalars are accepted. |
| `--strict` | Fail if a field expression such as `.config.name` refers to a missing map key. This does not change the behavior of `index` or Sprig lookup functions. |
| `--execute <name>` | Render the named template defined in the input instead of rendering the root template. |
| `-h, --help` | Show usage and exit successfully. |

Rendered text goes to stdout. Errors go to stderr and exit with status 1. An error during execution can leave partial output on stdout, so check the exit status before using the result. Only render templates you trust.

### Examples

Basic template rendering:

```sh
$ go-template -i sample/01_simple.yml
- a
- b
- c
```

Using range to iterate:

```sh
$ go-template -i sample/02_range.yml

- 0
- 1
- 2
- 3
- 4
```

Injecting values from a parameter file:

```sh
$ go-template -i sample/03_injection.yml -p sample/03_injection.val.yml
[1 2 3]

$ go-template -i sample/03_injection_list.yml -p sample/03_injection.val.yml

- item_1
- item_2
- item_3
```

Rendering just a named template, with missing map keys treated as errors:

```sh
# With a params.yml file containing: name: Ada
$ go-template --strict --execute greeting -p params.yml <<'TEMPLATE'
{{ define "greeting" }}Hello, {{ .name }}!
{{ end }}
TEMPLATE
Hello, Ada!
```

## License

See [LICENSE](LICENSE) for details.
