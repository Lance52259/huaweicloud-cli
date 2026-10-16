# ImportDataMapLineage

lineage import api

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/datamap/lineage/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    instanceId
  --input_source_id
    required    string    body    input sourceId
  --lineage_configs.[N].name
    required    string    body    node name
  --output_source_id
    required    string    body    output sourceId
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].column
    optional    string    body    column name
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].database
    optional    string    body    database name
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].is_exist
    optional    boolean    body    is exist
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].schema
    optional    string    body    schema name
  --lineage_configs.[N].column_lineages.[N].input_columns.[N].table
    optional    string    body    table name
  --lineage_configs.[N].column_lineages.[N].name
    optional    string    body    Column Lineage name
  --lineage_configs.[N].column_lineages.[N].output_column.column
    optional    string    body    column name
  --lineage_configs.[N].column_lineages.[N].output_column.database
    optional    string    body    database name
  --lineage_configs.[N].column_lineages.[N].output_column.is_exist
    optional    boolean    body    is exist
  --lineage_configs.[N].column_lineages.[N].output_column.schema
    optional    string    body    schema name
  --lineage_configs.[N].column_lineages.[N].output_column.table
    optional    string    body    table name
  --lineage_configs.[N].input_tables.[N].database
    optional    string    body    database name
  --lineage_configs.[N].input_tables.[N].is_exist
    optional    boolean    body    is_exist
  --lineage_configs.[N].input_tables.[N].schema
    optional    string    body    schema name
  --lineage_configs.[N].input_tables.[N].table
    optional    string    body    table name
  --lineage_configs.[N].output_table.database
    optional    string    body    database name
  --lineage_configs.[N].output_table.is_exist
    optional    boolean    body    is_exist
  --lineage_configs.[N].output_table.schema
    optional    string    body    schema name
  --lineage_configs.[N].output_table.table
    optional    string    body    table name
  --lineage_configs.[N].sql_statement
    optional    string    body    sql statement
```

## Examples

1. Run `hcloud DataArtsStudio ImportDataMapLineage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportDataMapLineage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "input_source_id": "value",
    "lineage_configs": [
      {
        "column_lineages": [
          {
            "input_columns": [
              {
                "column": "value",
                "database": "value",
                "is_exist": true,
                "schema": "value",
                "table": "value"
              }
            ],
            "name": "value",
            "output_column": {
              "column": "value",
              "database": "value",
              "is_exist": true,
              "schema": "value",
              "table": "value"
            }
          }
        ],
        "input_tables": [
          {
            "database": "value",
            "is_exist": true,
            "schema": "value",
            "table": "value"
          }
        ],
        "name": "value",
        "output_table": {
          "database": "value",
          "is_exist": true,
          "schema": "value",
          "table": "value"
        },
        "sql_statement": "value"
      }
    ],
    "output_source_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ImportDataMapLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  guids.[N].node
    string    node guid
  guids.[N].column_lineages.[N]
    array<string>    column lineages guids
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "guids": [
    {
      "column_lineages": [
        "dd10a433e2199f8fc5f38285394c3ac4"
      ],
      "node": "285cde264c25d20e030e5f7822097c22"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
