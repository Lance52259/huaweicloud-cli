# ListSnapshots4Api

Query snapshot

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-snapshots`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS ListSnapshots4Api --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSnapshots4Api --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud DAS ListSnapshots4Api --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
