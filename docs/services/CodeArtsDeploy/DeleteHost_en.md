# DeleteHost

This API is used to delete a host from a host cluster by ID.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    path    group_id
  --host_id
    required    string    path    host_id
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteHost --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "a94facdc4b1e40d799dbe6de91167072",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
