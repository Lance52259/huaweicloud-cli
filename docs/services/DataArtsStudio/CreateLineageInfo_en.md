# CreateLineageInfo

create lineage information

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/lineage/lineage-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --cluster_id
    optional    string    body    cluster id
  --connection_id
    optional    string    body    connection id
  --connection_name
    optional    string    body    connection name
  --data_source_type
    optional    string    body    datasource type
  --job_id
    optional    string    body    job id
  --node_name
    optional    string    body    node name
  --table_lineage.column_lineages.[N].input_columns.[N].column
    optional    string    body    column name
  --table_lineage.column_lineages.[N].input_columns.[N].database
    optional    string    body    database name
  --table_lineage.column_lineages.[N].input_columns.[N].schema
    optional    string    body    schema name
  --table_lineage.column_lineages.[N].input_columns.[N].table
    optional    string    body    table name
  --table_lineage.column_lineages.[N].output_columns.[N].column
    optional    string    body    column name
  --table_lineage.column_lineages.[N].output_columns.[N].database
    optional    string    body    database name
  --table_lineage.column_lineages.[N].output_columns.[N].schema
    optional    string    body    schema name
  --table_lineage.column_lineages.[N].output_columns.[N].table
    optional    string    body    table name
  --table_lineage.input_tables.[N].catalog
    optional    string    body    catalog name
  --table_lineage.input_tables.[N].database
    optional    string    body    database name
  --table_lineage.input_tables.[N].schema
    optional    string    body    schema name
  --table_lineage.input_tables.[N].table
    optional    string    body    table name
  --table_lineage.output_tables.[N].catalog
    optional    string    body    catalog name
  --table_lineage.output_tables.[N].database
    optional    string    body    database name
  --table_lineage.output_tables.[N].schema
    optional    string    body    schema name
  --table_lineage.output_tables.[N].table
    optional    string    body    table name
  --workspace_id
    optional    string    body    workspace id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateLineageInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateLineageInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "connection_id": "string",
    "connection_name": "string",
    "data_source_type": "string",
    "job_id": "string",
    "node_name": "string",
    "table_lineage": {
      "column_lineages": [
        {
          "input_columns": [
            {
              "column": "string",
              "database": "string",
              "schema": "string",
              "table": "string"
            }
          ],
          "output_columns": [
            {
              "column": "string",
              "database": "string",
              "schema": "string",
              "table": "string"
            }
          ]
        }
      ],
      "input_tables": [
        {
          "catalog": "string",
          "database": "string",
          "schema": "string",
          "table": "string"
        }
      ],
      "output_tables": [
        {
          "catalog": "string",
          "database": "string",
          "schema": "string",
          "table": "string"
        }
      ]
    },
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateLineageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
