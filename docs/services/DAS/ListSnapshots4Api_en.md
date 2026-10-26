# ListSnapshots4Api

Query snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-snapshots`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --cur_page
    optional    integer    query    Current page number
  --end_at
    optional    integer    query    End time (Unix timestamp, in milliseconds)
  --module
    optional    integer    query    Module
  --per_page
    optional    integer    query    Number of records per page
  --start_at
    optional    integer    query    Start time (Unix timestamp, in milliseconds)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListSnapshots4Api --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSnapshots4Api --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_at": 1,
    "module": 1,
    "per_page": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListSnapshots4Api --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    integer    Snapshot ID
  items.[N].status
    integer    Snapshot Status
  items.[N].create_at
    integer    Lock snapshot creation time
  items.[N].find_lock
    integer    Whether lock is found
  count
    integer    Snapshot total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
