# CreateRemoteAssistance

Creates remote assistance.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/{{desktop_id}}/remote-assistance`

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
hcloud Workspace CreateRemoteAssistance --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  share_space_id
    string    Collaborative space ID.
  status
    string    Collaborative space status.
    - **OPEN**: The collaborative space has been created.
    - **CLOSE**: The collaborative space has been closed.
    - **WAIT_USER_CONFIRM**: waiting for the user to confirm remote assistance
    - **WAIT_USER_ACCESS**: waiting for the user to enable remote assistance
  desktop_id
    string    Desktop ID.
  initiator_type
    string    Initiator type.
    - **ADMIN_INITIATE**: initiated by the administrator
    - **ENDUSER_INITIATE**: initiated by end users
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_id": "a130ab3a-72bf-4b71-baa9-af4987c8e338",
  "initiator_type": "ADMIN_INITIATE",
  "share_space_id": "abvccch3jk12h3kj123hkj12",
  "status": "OPEN"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
