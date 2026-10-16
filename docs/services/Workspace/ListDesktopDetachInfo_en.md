# ListDesktopDetachInfo

Queries desktop unbinding information.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}/detach-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
```

## Examples

```bash
hcloud Workspace ListDesktopDetachInfo --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  desktop_detach_infos.[N].desktop_id
    string    Desktop ID.
  desktop_detach_infos.[N].desktop_name
    string    Desktop name.
  desktop_detach_infos.[N].user_id
    string    User ID.
  desktop_detach_infos.[N].user_name
    string    Username.
  desktop_detach_infos.[N].user_group
    string    User permissions.
  desktop_detach_infos.[N].detach_time
    string    Unbinding time.
  desktop_detach_infos.[N].type
    string    Object type. Options:
    - **USER**: user
    - **GROUP**: user group
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_detach_infos": [
    {
      "desktop_id": "string",
      "desktop_name": "string",
      "detach_time": "string",
      "type": "USER",
      "user_group": "string",
      "user_id": "string",
      "user_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
