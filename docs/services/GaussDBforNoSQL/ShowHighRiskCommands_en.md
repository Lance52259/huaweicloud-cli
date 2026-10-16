# ShowHighRiskCommands

This API is used to query high-risk commands supported by a GeminiDB Redis instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/high-risk-commands`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowHighRiskCommands --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commands": [
    {
      "name": "newKeys",
      "origin_name": "keys"
    },
    {
      "name": "newFlushdb",
      "origin_name": "flushdb"
    },
    {
      "name": "newFlushall",
      "origin_name": "flushall"
    },
    {
      "name": "newHgetall",
      "origin_name": "hgetall"
    },
    {
      "name": "newHkeys",
      "origin_name": "hkeys"
    },
    {
      "name": "newHvals",
      "origin_name": "hvals"
    },
    {
      "name": "newSmembers",
      "origin_name": "smembers"
    }
  ]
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
