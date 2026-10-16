# ListConnections

Query connection list

- Service: DGC (DGC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/connections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    workspace id
  --connectionName
    optional    string    query    Connection name.
  --limit
    optional    integer    query    Paging parameters, limited quantity per page, ranging from 1 to 100
  --offset
    optional    integer    query    Paging parameters, page count
```

## Examples

1. Run `hcloud DGC ListConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DGC ListConnections --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connectionName": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DGC ListConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    -
  connections.[N].name
    string    -
  connections.[N].type
    string    -
  connections.[N].config
    object    -
  connections.[N].description
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
