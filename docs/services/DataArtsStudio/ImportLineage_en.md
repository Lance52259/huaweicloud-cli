# ImportLineage

lineage import

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/lineage/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --[N].column_lineages.[N].input_columns.[N].column
    optional    string    body    column name
  --[N].column_lineages.[N].input_columns.[N].database
    optional    string    body    database name
  --[N].column_lineages.[N].input_columns.[N].schema
    optional    string    body    schema name
  --[N].column_lineages.[N].input_columns.[N].table
    optional    string    body    table name
  --[N].column_lineages.[N].name
    optional    string    body    node name
  --[N].column_lineages.[N].output_columns.[N].column
    optional    string    body    column name
  --[N].column_lineages.[N].output_columns.[N].database
    optional    string    body    database name
  --[N].column_lineages.[N].output_columns.[N].schema
    optional    string    body    schema name
  --[N].column_lineages.[N].output_columns.[N].table
    optional    string    body    table name
  --[N].input_tables.[N].database
    optional    string    body    database name
  --[N].input_tables.[N].schema
    optional    string    body    schema name
  --[N].input_tables.[N].table
    optional    string    body    table name
  --[N].name
    optional    string    body    node name
  --[N].output_tables.[N].database
    optional    string    body    database name
  --[N].output_tables.[N].schema
    optional    string    body    schema name
  --[N].output_tables.[N].table
    optional    string    body    table name
  --[N].source_connection_id
    optional    string    body    source connectionId
  --[N].target_connection_id
    optional    string    body    target connectionId
```

## Examples

1. Run `hcloud DataArtsStudio ImportLineage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ImportLineage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "column_lineages": [
      {
        "input_columns": [
          {
            "column": "value",
            "database": "value",
            "schema": "value",
            "table": "value"
          }
        ],
        "name": "value",
        "output_columns": [
          {
            "column": "value",
            "database": "value",
            "schema": "value",
            "table": "value"
          }
        ]
      }
    ],
    "input_tables": [
      {
        "database": "value",
        "schema": "value",
        "table": "value"
      }
    ],
    "name": "value",
    "output_tables": [
      {
        "database": "value",
        "schema": "value",
        "table": "value"
      }
    ],
    "source_connection_id": "value",
    "target_connection_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ImportLineage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    node name
  [N].type_name
    string    entity type
  [N].qualified_name
    string    qualified name
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "name": "test",
    "qualified_name": "manual.a0683065-cfb6-42d3-a0ff-87b2cc5e3c79@node.0833a5737480d53b2f25c010dc1a7b88-workspace-ee119e8faee347a389e8c295b926331c",
    "type_name": "Node"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
