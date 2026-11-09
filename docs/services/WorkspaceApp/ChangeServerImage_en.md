# ChangeServerImage

Modifies the server image.
> - If the server image differs from the server group image, the server image can be switched to the server group image. Only for images under the same circumstances such as OS, free version, and paid version (source & price). Or you can purchase new servers, or delete or unsubscribe from old servers.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/{{server_id}}/actions/change-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ChangeServerImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ChangeServerImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image_id": "35998d9a-14f2-48fc-832b-6fc0074dc8f8",
    "image_product_id": "35998d9a-14f2-48fc-832b-6fc0074dc8f8",
    "image_type": "private",
    "os_type": "windows",
    "update_access_agent": true
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ChangeServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
