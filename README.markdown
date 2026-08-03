# SQL IMUX

[![Go Reference](https://pkg.go.dev/badge/github.com/samlitowitz/sqlimux.svg)](https://pkg.go.dev/github.com/samlitowitz/sqlimux)
[![Pipes](https://github.com/samlitowitz/sqlimux/actions/workflows/pipes.yaml/badge.svg?branch=master)](https://github.com/samlitowitz/sqlimux/actions/workflows/pipes.yaml)

SQL IMUX runs the same query across multiple servers and combines the results.

# Table of Contents
1. [Installation](#installation)
2. [Usage](#usage)
3. [Supported Databases](#supported-databases)

# Installation
`go install github.com/samlitowitz/sqlimux/cmd/sqlimux@latest`

# Usage
```shell
 sqlimux sql-file-to-execute.sql --targets targets.json
```

Example output on standard out with `includeTargetID` enabled.

```text
targetID,integer_col
sqlite2,
sqlite2,1
sqlite1,
sqlite1,1
postgres,
postgres,2
mysql,
mysql,4
```

## Configuration
The targets file follows the JSON Schema defined in [assets/schema/targets.json](assets/schema/targets.json).

Here is an example.

```json
{
  "includeTargetID": true,
  "targets": [
    {
      "targetID": "postgres",
      "type": "postgres",
      "dsn": "postgres://user:password@127.0.0.1:5432/user"
    },
    {
      "targetID": "mysql",
      "type": "mysql",
      "dsn": "user:password@tcp(127.0.0.1:3306)/public?multiStatements=true"
    },
    {
      "targetID": "sqlite1",
      "type": "sqlite",
      "dsn": "file:test_1.db"
    },
    {
      "targetID": "sqlite2",
      "type": "sqlite",
      "dsn": "file:test_2.db"
    }
  ]
}
```

# Supported Databases
The following databases are currently supported
- MySQL
- Postgres
- SQLite
