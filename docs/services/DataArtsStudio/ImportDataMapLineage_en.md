# ImportDataMapLineage

lineage import api

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/datamap/lineage/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ImportDataMapLineage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportDataMapLineage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "input_source_id": "string",
    "lineage_configs": [
      {
        "column_lineages": [
          {
            "input_columns": [
              {
                "column": "string",
                "database": "string",
                "is_exist": true,
                "schema": "string",
                "table": "string"
              }
            ],
            "name": "string",
            "output_column": {
              "column": "string",
              "database": "string",
              "is_exist": true,
              "schema": "string",
              "table": "string"
            }
          }
        ],
        "input_tables": [
          {
            "database": "string",
            "is_exist": true,
            "schema": "string",
            "table": "string"
          }
        ],
        "name": "string",
        "output_table": {
          "database": "string",
          "is_exist": true,
          "schema": "string",
          "table": "string"
        },
        "sql_statement": "string"
      }
    ],
    "output_source_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ImportDataMapLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
