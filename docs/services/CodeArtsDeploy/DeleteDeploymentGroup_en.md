# DeleteDeploymentGroup

This interface is used to delete a host cluster based on the host cluster ID. This interface will no longer be maintained after September 30, 2024.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `DELETE /v2/host-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Specifies the host cluster ID.
```

## Examples

```bash
hcloud CodeArtsDeploy DeleteDeploymentGroup --cli-profile=profileName --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    List of host cluster IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "f3938bd63e354d2bb9d9cf7b5dc3bf95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
