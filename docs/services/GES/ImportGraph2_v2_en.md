# ImportGraph2

This API is used to import data to graphs incrementally.
> To prevent failures in restoring the imported graph data during system restarting, do not delete the data stored on OBS when the graph is in use.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/import-graph`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --delimiter
    optional    string    body    Field separator in a CSV file. The default value is comma (,). The default element separator in a field of the list/set type is semicolon (;).
  --edgeset_format
    optional    string    body    Format of the edge data set. Currently, only the CSV format is supported.The CSV format is used by default.
  --edgeset_path
    optional    string    body    Edge file directory or name
  --log_dir
    optional    string    body    Directory for storing logs of imported graphs. This directory stores the data that fails to be imported during graph creation and detailed error causes.
  --offline
    optional    boolean    body    Whether offline import is selected. The value is true or false, and the default value is false.
  --parallel_edge.action
    optional    string    body    Processing mode of repetitive edges. The value can be allow, ignore, or override. The default value is allow.
  --parallel_edge.ignore_label
    optional    boolean    body    Whether to ignore labels on repetitive edges. The value is true or false, and the default value is true.
  --parallel_edge.sort_key_column
    optional    string    body    Position of sortKey in the edge file. Currently, only lastColumn is supported. If the edge file does not contain sortKey, this parameter is not transferred.
  --schema_path
    optional    string    body    Path for storing the metadata file of the new data.
  --trim_quote
    optional    string    body    Field quote character in a CSV file. The default value is double quotation marks ("). They are used to enclose a field if the field contains separators or line breaks.
  --vertexset_format
    optional    string    body    Format of the vertex data set. Currently, only the CSV format is supported.The CSV format is used by default.
  --vertexset_path
    optional    string    body    Vertex file directory or name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES ImportGraph2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES ImportGraph2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delimiter": "string",
    "edgeset_format": "string",
    "edgeset_path": "string",
    "log_dir": "string",
    "offline": true,
    "parallel_edge": {
      "action": "string",
      "ignore_label": true,
      "sort_key_column": "string"
    },
    "schema_path": "string",
    "trim_quote": "string",
    "vertexset_format": "string",
    "vertexset_path": "string"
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
hcloud GES ImportGraph2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "b4f2e9a0-0439-4edd-a3ad-199bb523b613"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.8013",
  "error_msg": "parameter format error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
