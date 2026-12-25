# pulumi2crd

[![Hercules CI](https://hercules-ci.com/api/v1/site/github/account/UnstoppableMango/project/pulumi2crd/badge)](https://hercules-ci.com/github/UnstoppableMango/pulumi2crd)

Similar to [crd2pulumi](https://github.com/pulumi/crd2pulumi) but backwards.

## Usage

```shell
pulumi2crd -group git -domain example.com -o crds schema.json
```

Writes one `<plural>.<group>.<domain>.yml` per resource in each Pulumi package schema (JSON or YAML) to the `-o` directory, which must exist and defaults to the current directory.
`-group` and `-domain` are required DNS subdomains; the CRDs' API group is `<group>.<domain>`.

Object types are expanded inline, since CRD schemas can't use `$ref`, and a type that contains itself is an error.
Unions of an integer and a string become `x-kubernetes-int-or-string`; other unions, and `any`, `json`, assets and archives, become `x-kubernetes-preserve-unknown-fields`.
A reference to another resource is a string, its ID.

## Development

|           target | description                                  |
| ---------------: | :------------------------------------------- |
|      `<default>` | `build`                                      |
|          `build` | Builds `bin/pulumi2crd`                      |
|           `test` | Runs all test suites                         |
|         `format` | Runs all formatting targets                  |
|           `lint` | Runs all linting targets                     |
|         `docker` | Builds `ghcr.io/unstoppablemango/pulumi2crd` |
| `bin/pulumi2crd` | Builds the generator CLI                     |
