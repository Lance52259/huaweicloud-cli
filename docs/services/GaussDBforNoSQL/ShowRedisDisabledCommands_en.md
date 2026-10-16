# ShowRedisDisabledCommands

This API is used to query disabled commands for GeminiDB Redis instances.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/redis/instances/{{instance_id}}/disabled-commands`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Disabled type
    **Constraints**
    N/A
    **Range**
    - command
    - key
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum records to be queried
    **Constraints**
    N/A
    **Range**
    1–50
    **Default Value**
    50
  --offset
    optional    integer    query    **Definition**
    Index position. If offset is set to N, the command information is queried from the N+1 piece of data.
    **Constraints**
    N/A
    **Range**
    >=0
    **Default Value**
    0
```

## Examples

1. Run `hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowRedisDisabledCommands --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disabled_type": "key",
  "keys": [
    {
      "commands": [
        "get"
      ],
      "db_id": "0",
      "key": "name"
    },
    {
      "commands": [
        "get",
        "set"
      ],
      "db_id": "0",
      "key": "address"
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
