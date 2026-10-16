# ListSnapshots

Query snapshot list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/instance/list-snapshots`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language preference
  --connection_id
    required    string    path    Connection ID
  --end_at
    required    integer    query    End timestamp (in milliseconds)
  --module
    required    integer    query    lock type, dead lock type is 2
  --start_at
    required    integer    query    Start timestamp (in milliseconds)
  --cur_page
    optional    integer    query    Current page number (defaults to 1 for initial query)
  --per_page
    optional    integer    query    size of items per page
```

## Examples

1. Run `hcloud DAS ListSnapshots --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSnapshots --skeleton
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
hcloud DAS ListSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].id
    integer    Snapshot ID
  items.[N].status
    integer    Status indicator: 0 for waiting, 1 for running, 2 for failed, 3 for successful
  items.[N].create_at
    integer    Creation time
  items.[N].find_lock
    integer    Lock detection flag: 1 indicates lock detected, 0 indicates no lock
  items.[N].happen_at
    integer    Time when the lock occurred
  count
    integer    Number of snapshots
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "items": [
    {
      "create_at": 1752111119275,
      "find_lock": 1,
      "happen_at": 1752111106000,
      "id": 32,
      "status": 3
    },
    {
      "create_at": 1752031504558,
      "find_lock": 0,
      "id": 29,
      "status": 3
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
