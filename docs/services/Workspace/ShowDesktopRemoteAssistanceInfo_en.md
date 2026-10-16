# ShowDesktopRemoteAssistanceInfo

Queries remote assistance data by desktop ID.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}/remote-assistance`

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
hcloud Workspace ShowDesktopRemoteAssistanceInfo --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  share_space_id
    string    Collaborative space ID.
  invitation_code
    string    Collaborative space invitation code (eight characters consisting of uppercase letters and digits).
  share_space_name
    string    Collaborative space name.
  share_space_passwd
    string    Collaborative space password.
  private_share_link
    string    Shared Direct Connect link.
  internet_share_link
    string    Shared Internet access link.
  create_time
    string    Creation time (UTC time, yyyy-MM-dd'T'HH:mm:ss'Z).'
  status
    string    Collaborative space status.
    - **OPEN**: The collaborative space has been created.
    - **CLOSE**: The collaborative space has been closed.
    - **WAIT_USER_CONFIRM**: waiting for the user to confirm remote assistance
    - **WAIT_USER_ACCESS**: waiting for the user to enable remote assistance
  failed_reason
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2022-03-28T00:00:00Z",
  "internet_share_link": "https://127.0.0.1:9445/#/share-space?username=xxx\u0026workspace_id=xxx\u0026code=D1F32GF6",
  "invitation_code": "D1F32AA6",
  "private_share_link": "https://127.0.0.1:9445/#/share-space?username=xxx\u0026workspace_id=xxx\u0026code=D1F32GF6",
  "share_space_id": "abvccch3jk12h3kj123hkj12",
  "share_space_name": "testShareSpaceName",
  "status": "OPEN"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
