# ExportGraph2

Exporting a Graph.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/export-graph`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud GES ExportGraph2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES ExportGraph2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "edge_set_name": "value",
    "graph_export_path": "value",
    "paginate": {
      "enable": true,
      "num_thread": 1,
      "row_count_per_file": 1
    },
    "schema_name": "value",
    "vertex_set_name": "value"
  },
  "path": {
    "graph_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GES ExportGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
