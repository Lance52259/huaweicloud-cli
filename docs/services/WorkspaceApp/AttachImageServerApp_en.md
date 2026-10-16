# AttachImageServerApp

Distributes application software information to an image instance. Administrators can download and install application software as required.
* Currently, only software information from the cloud application repository is supported.
* Software information can be distributed only to instances that are running properly or do not have ongoing image tasks.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/attach-app`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of the image instance.
  --items.[N]
    required    array<string>    body    Unique ID of software in the cloud application repository.
```

## Examples

1. Run `hcloud WorkspaceApp AttachImageServerApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp AttachImageServerApp --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp AttachImageServerApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uri
    string    Distributes URIs of software information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "uri": "Input length = 4154; output length = 3111. **CertUtil**: -decode command executed. C:\\Windows\\system32\u003ecurl -s \"http://wks-app-26a0420e9e2845********RK4SWHHL\u0026"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
