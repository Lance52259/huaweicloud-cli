# ShowShareSpaceConfig

Queries default user configurations of a collaborative desktop. (This function is in the open beta test. To use it, contact the administrator.)

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/share-space/configuration`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    query    Queries default user configurations of a collaborative desktop. **share-space-user-conf**.
```

## Examples

```bash
hcloud Workspace ShowShareSpaceConfig --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config_name
    string    Configuration name.
  config_value
    string    Configuration value, which is a JSON string. '{"share_space_name":"Collaborative space", "use_share_password": Whether to use the collaboration password: true/false, "allow_anonymous": Whether to join the collaboration anonymously: true/false, "audio_and_video": Whether to use audio,"AUDIO"/"NONE"/"AUDIO_AND_VIDEO","keyboard_mouse_ctl": Whether keyboard and mouse operations can be performed on the desktop: true/false,"anonymous_input_ctrl": Whether to grant the keyboard and mouse input permission to anonymous users: true/false, "is_user_confirm_enabled": Whether a user response is required: true/false,"wait_confirm_time": Waiting time (30-180s)}.'
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_name": "share-space-user-conf",
  "config_value": "'{\"share_space_name\":\"Collaborative space\", \"use_share_password\":true, \"allow_anonymous\":true, \"audio_and_video\":\"AUDIO\",\"keyboard_mouse_ctl\":false, \"anonymous_input_ctrl\":false, \"is_user_confirm_enabled\":false,\"wait_confirm_time\":30}'"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
