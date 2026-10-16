# ShowSessionTypes

Queries session packages.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/session-type`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cloud_service_type
    optional    string    body    Code of the cloud service type to which the resource belongs.
    - hws.service.type.vdi
    - hws.service.type.marketplace
  --resource_spec_code
    optional    string    body    Resource specification code.
  --resource_type
    optional    string    body    Resource type.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  --session_type
    optional    string    body    Session type.
    - **CPU**
    - **GPU**
```

## Examples

1. Run `hcloud WorkspaceApp ShowSessionTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ShowSessionTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cloud_service_type": "value",
    "resource_spec_code": "value",
    "resource_type": "value",
    "session_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ShowSessionTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  session_types.[N].resource_spec_code
    string    Resource specification code.
  session_types.[N].session_type
    string    Session type.
    - **CPU**
    - **GPU**
  session_types.[N].resource_type
    string    Resource type.
    -**hws.resource.type.workspace.volume**: Workspace desktop disk
    -**hws.resource.type.workspace.desktop**: Workspace desktop
    -**hws.resource.type.workspace.appstream**: Workspace Application Streaming
    -**hws.resource.type.workspace.appstreamsession**: Workspace Application Streaming multi-session
  session_types.[N].cloud_service_type
    string    Code of the cloud service type to which the resource belongs.
    - hws.service.type.vdi
    - hws.service.type.marketplace
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "session_types": [
    {
      "cloud_service_type": "hws.service.type.vdi",
      "resource_spec_code": "workspace.appstreamsession.premium",
      "resource_type": "hws.resource.type.workspace.appstreamsession",
      "session_type": "GPU"
    },
    {
      "cloud_service_type": "hws.service.type.vdi",
      "resource_spec_code": "workspace.appstreamsession.standard",
      "resource_type": "hws.resource.type.workspace.appstreamsession",
      "session_type": "CPU"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
