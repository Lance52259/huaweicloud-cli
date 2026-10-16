# DeleteDeploymentHost

This interface is used to delete a host based on the host ID. This interface will no longer be maintained after September 30, 2024.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
  --host_id
    required    string    path    Host ID
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteDeploymentHost --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  host_id
    string    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "host_id": "300d6d2e53624d0da08b182099ad10f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
