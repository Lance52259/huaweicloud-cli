# ShowQuota

This API is used to get user quota information list

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DLI ShowQuota --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  quotas
    string    -
  quotas.resources
    array    -
  quotas.resources.max
    integer    Maximum Quota Value
  quotas.resources.min
    integer    Minimum Quota Value
  quotas.resources.quota
    integer    Current Quota
  quotas.resources.type
    string    -
  quotas.resources.used
    integer    Used Quota
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "quotas": {
    "resources": [
      {
        "max": 0,
        "min": 0,
        "quota": 0,
        "type": "string",
        "used": 0
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
