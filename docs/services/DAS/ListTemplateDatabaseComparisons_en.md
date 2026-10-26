# ListTemplateDatabaseComparisons

Query template Database comparison list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/query-tpl-db-cmp-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at1
    required    integer    query    End time of comparison period 1, Unix timestamp, in milliseconds
  --instance_id
    required    string    query    Instance ID, unique identifier of the instance
  --start_at1
    required    integer    query    Start time of comparison period 1, Unix timestamp, in milliseconds
  --asc
    optional    boolean    query    Sort order, true (ascending), false (descending)
  --db_name_list
    optional    array<string>    query    Database list
  --end_at2
    optional    integer    query    End time of comparison period 2, Unix timestamp, in milliseconds
  --keyword
    optional    string    query    Keywords
  --node_id
    optional    string    query    Node ID, unique identifier of the instance node
  --operation
    optional    string    query    Operation type, can be combined, separated by commas
  --size
    optional    integer    query    Quantity, default 30
  --sort
    optional    string    query    Sort field
  --start_at2
    optional    integer    query    Start time of comparison period 2, Unix timestamp, in milliseconds
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListTemplateDatabaseComparisons --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListTemplateDatabaseComparisons --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "db_name_list": [
      "value1"
    ],
    "end_at1": 1,
    "end_at2": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation": "value",
    "size": 1,
    "sort": "value",
    "start_at1": 1,
    "start_at2": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListTemplateDatabaseComparisons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  db_name_list.[N]
    array<string>    Database list
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
