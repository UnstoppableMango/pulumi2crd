# pulumi2crd

[![Hercules CI](https://hercules-ci.com/api/v1/site/github/account/UnstoppableMango/project/pulumi2crd/badge)](https://hercules-ci.com/github/UnstoppableMango/pulumi2crd)

Similar to [crd2pulumi](https://github.com/pulumi/crd2pulumi) but backwards.

## Usage

```shell
pulumi2crd -o crds schema.json
```

Writes one `<name>.yml` per resource in each Pulumi package schema (JSON or YAML) to the `-o` directory, which must exist and defaults to the current directory.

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
