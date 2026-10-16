# ChangeShareName

This API is used to change the name of an SFS Turbo file system.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST 02 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --change_name.name
    required    string    body    Name of the SFS Turbo file system to be modified
```

## Examples

```bash
hcloud SFSTurbo ChangeShareName --cli-profile=profileName --project_id=value --share_id=value --change_name.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
