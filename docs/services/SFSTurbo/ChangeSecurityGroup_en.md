# ChangeSecurityGroup

This API is used to change the security group associated with an SFS Turbo file system. Security group change is an asynchronous task. You can check whether the security group is changed based on the value of **sub_status** returned after calling the API to query details of a file system. If value **232** is returned, the security group has been changed.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `POST 01 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --change_security_group.security_group_id
    required    string    body    ID of the security group to be changed
```

## Examples

```bash
hcloud SFSTurbo ChangeSecurityGroup --cli-profile=profileName --project_id=value --share_id=value --change_security_group.security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    ID of the SFS Turbo file system
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "id": "67d4bd5e-7b2f-4c24-9a0b-c0038940c6f8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
