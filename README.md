<p align="center"><img src="docs/assets/banner.png" alt="template: A small CLI that renders Go templates with Sprig functions and YAML parameters" width="880"></p>
<p align="center"><strong>A small CLI that renders Go templates with Sprig functions and YAML parameters</strong></p>
<p align="center"><a href="LICENSE"><img src="https://img.shields.io/github/license/conao3/go-template" alt="License"></a> <a href="https://github.com/conao3/go-template/stargazers"><img src="https://img.shields.io/github/stars/conao3/go-template?style=flat" alt="GitHub stars"></a></p>
<p align="center"><a href="#installation">Installation</a> | <a href="#usage">Usage</a> | <a href="#license">License</a></p>

# template

Rendering Go `text/template` files from the command line usually requires writing a custom wrapper just to load YAML values and register helper functions. `template` (installed as `go-template`) is a compact CLI that evaluates Go templates with Sprig v3 functions and YAML parameter files from disk or standard input.

## Installation

```sh
go install [github.com/conao3/go-template@latest](https://github.com/conao3/go-template@latest)
```

## Usage

Render a template file with a YAML parameter file:

```sh
go-template -i sample/template.tmpl -p sample/params.yaml
```

Pipe a template through standard input and fail on missing keys with `--strict`:

```sh
echo 'Hello, {{ .name | upper }}!' | go-template -p sample/params.yaml --strict
```

Example output:

```text
Hello, CONAO3!
```

### Options

| Flag                    | Description                                             |
| ----------------------- | ------------------------------------------------------- |
| `-i`, `--input <file>`  | Read the template from a file instead of standard input |
| `-p`, `--param <file>`  | Load template data from a YAML parameter file           |
| `--strict`              | Return an error when a referenced key is missing        |
| `--execute <name>`      | Execute a named sub-template defined inside the input   |

### Capabilities

- Supports standard Go `text/template` syntax alongside the Sprig v3 function library.
- Reads templates from `-i`/`--input` or standard input for shell pipelines.
- Includes runnable sample templates and YAML inputs under `sample/`.

## License

Licensed under the Apache-2.0 License. See [LICENSE](LICENSE) for details.
