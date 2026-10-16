# ChangeServerImage

Modifies the server image.
> - If the server image differs from the server group image, the server image can be switched to the server group image. Only for images under the same circumstances such as OS, free version, and paid version (source & price). Or you can purchase new servers, or delete or unsubscribe from old servers.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/{{server_id}}/actions/change-image`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
  --image_id
    required    string    body    Specifies the image ID, which must be different from the original image ID of the server.
  --image_type
    required    string    body    Image Type
    * `gold` - Marketplace image
    * `public` - Public image
    * `private` - Private image
    * `shared` - Shared image
    * `other` - Others.
  --os_type
    required    string    body    System type. Currently, only Windows is supported.
    * `Linux` -
    * `Windows` -
    * `Other` -
  --image_product_id
    optional    string    body    Specifies the product ID of the image. This parameter is mandatory when the image is a Marketplace image.
  --update_access_agent
    optional    boolean    body    Whether to automatically upgrade the HDA version.
```

## Examples

1. Run `hcloud WorkspaceApp ChangeServerImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ChangeServerImage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "image_id": "value",
    "image_product_id": "value",
    "image_type": "value",
    "os_type": "value",
    "update_access_agent": true
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ChangeServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "575768277444198400"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
