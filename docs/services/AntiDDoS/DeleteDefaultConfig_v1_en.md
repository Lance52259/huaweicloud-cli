# DeleteDefaultConfig

Deleting the Default Anti-DDoS Policy Configured for Newly Purchased Public IP Addresses

- Service: AntiDDoS (AntiDDoS)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/antiddos/default-config`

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
hcloud AntiDDoS DeleteDefaultConfig/v1 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Internal error code
  error_msg
    string    Internal error description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "10000000",
  "error_msg": "Ok",
  "task_id": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
