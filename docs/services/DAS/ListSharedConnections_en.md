# ListSharedConnections

Query sharing list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/get-shared-list`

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
    optional    string    query    Current page number
  --keywords
    optional    string    query    Search Keywords
  --per_page
    optional    string    query    Number of records per page
```

## Examples

1. Run `hcloud DAS ListSharedConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSharedConnections --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": "value",
    "keywords": "value",
    "per_page": "value"
  }
}
```

```bash
hcloud DAS ListSharedConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Shared connection list Total count
  data.[N].user_id
    string    User ID
  data.[N].user_name
    string    Username
  data.[N].shared_time
    integer    Shared connection creation time
  data.[N].expired_time
    integer    Shared connection expiration time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
