package main

import (
	"fmt"
	"io"
	"os"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/goccy/go-yaml"
	flags "github.com/jessevdk/go-flags"
)

type options struct {
	Input   string  `short:"i" long:"input" value-name:"FILE" description:"Input template file (use - for stdin)" default:"-"`
	Param   string  `short:"p" long:"param" value-name:"FILE" description:"YAML parameter file"`
	Strict  bool    `long:"strict" description:"Fail on missing map keys in template field expressions"`
	Execute *string `long:"execute" value-name:"NAME" description:"Execute a named template instead of the input's root"`
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var opts options
	parser := flags.NewParser(&opts, flags.Default&^flags.PrintErrors)
	positional, err := parser.ParseArgs(args)
	if help, ok := err.(*flags.Error); ok && help.Type == flags.ErrHelp {
		if _, err := io.WriteString(stdout, help.Message); err != nil {
			_, _ = fmt.Fprintf(stderr, "go-template: write help: %v\n", err)
			return 1
		}
		return 0
	}
	if err == nil {
		switch {
		case len(positional) > 0:
			err = fmt.Errorf("unexpected argument: %q", positional[0])
		case opts.Execute != nil && *opts.Execute == "":
			err = fmt.Errorf("--execute requires a non-empty template name")
		default:
			err = render(opts, stdin, stdout)
		}
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "go-template: %v\n", err)
		return 1
	}
	return 0
}

func render(opts options, stdin io.Reader, stdout io.Writer) error {
	var (
		body   []byte
		source string
		err    error
	)
	switch opts.Input {
	case "", "-":
		source = "stdin"
		body, err = io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("read template from stdin: %w", err)
		}
	default:
		source = fmt.Sprintf("%q", opts.Input)
		body, err = os.ReadFile(opts.Input)
		if err != nil {
			return fmt.Errorf("read template: %w", err)
		}
	}

	tmpl := template.New("base").Funcs(sprig.FuncMap())
	if opts.Strict {
		tmpl.Option("missingkey=error")
	}
	tmpl, err = tmpl.Parse(string(body))
	if err != nil {
		return fmt.Errorf("parse template from %s: %w", source, err)
	}

	var param any
	if opts.Param != "" {
		data, err := os.ReadFile(opts.Param)
		if err != nil {
			return fmt.Errorf("read parameters: %w", err)
		}
		if err := yaml.Unmarshal(data, &param); err != nil {
			return fmt.Errorf("parse parameters from %q: %w", opts.Param, err)
		}
	}

	if opts.Execute != nil {
		if err := tmpl.ExecuteTemplate(stdout, *opts.Execute, param); err != nil {
			return fmt.Errorf("execute template %q from %s: %w", *opts.Execute, source, err)
		}
	} else if err := tmpl.Execute(stdout, param); err != nil {
		return fmt.Errorf("execute template from %s: %w", source, err)
	}
	return nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
