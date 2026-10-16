# CheckWhetherHostGroupCanBeCreated

This API is used to check whether the current user has permissions to create a host cluster in a project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/host-groups/creatable/{{project_id}}/permissions`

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
hcloud CodeArtsDeploy CheckWhetherHostGroupCanBeCreated --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  can_created
    boolean    Whether you have permissions to create a host cluster. true: Authorized. false: Not authorized.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_created": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
