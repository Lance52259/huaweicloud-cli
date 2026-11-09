# ExportGraph2

Exporting a Graph.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/export-graph`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --edge_set_name
    required    string    body    Exported edge file name
  --graph_export_path
    required    string    body    OBS path to which a graph is exported
  --schema_name
    required    string    body    Name of the exported metadata file
  --vertex_set_name
    required    string    body    Exported vertex file name
  --paginate.enable
    optional    boolean    body    Whether to enable pagination. The default value is true. If pagination is not required, set this parameter to false.
  --paginate.num_thread
    optional    integer    body    Number of concurrent threads when graphs are exported by page. The default value is 8.
  --paginate.row_count_per_file
    optional    integer    body    Maximum number of rows in each file when graphs are exported by page. The default value is 10000000.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES ExportGraph2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES ExportGraph2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "edge_set_name": "string",
    "graph_export_path": "string",
    "paginate": {
      "enable": true,
      "num_thread": 0,
      "row_count_per_file": 0
    },
    "schema_name": "string",
    "vertex_set_name": "string"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GES ExportGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of an asynchronous job
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f99f60f1-bba6-4cde-bd1a-ff4bdd1fd500000168232"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8011",
  "error_msg": "graph [demo] is not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
