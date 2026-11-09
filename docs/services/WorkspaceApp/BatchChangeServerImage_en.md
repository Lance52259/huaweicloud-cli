# BatchChangeServerImage

Modifies server images in batches.
> - A server image can be switched to a server group image if the two images are different. This operation is allowed only for images under the same circumstances such as OS, free version, and paid version (source & price). Otherwise, you can purchase new servers, or delete or unsubscribe from old servers.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/actions/batch-change-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    body    Image ID, which must be different from the original image ID of the server.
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
    optional    string    body    Product ID of the image. This parameter is mandatory when the image is a marketplace image.
  --server_ids.[N]
    optional    array<string>    body    Application streaming server IDs.
  --update_access_agent
    optional    boolean    body    Whether to automatically upgrade the HDA.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp BatchChangeServerImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchChangeServerImage --skeleton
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
    "server_ids": [
      {}
    ],
    "update_access_agent": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp BatchChangeServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].server_id
    string    Server ID.
  items.[N].job_id
    string    Task ID.
  items.[N].error_code
    string    Error code of a failure.
  items.[N].error_message
    string    Failure cause.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "error_code": "",
      "error_message": "",
      "job_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    },
    {
      "error_code": "WKS.00129901",
      "error_message": "The service is now unavailable to process the request.",
      "job_id": "",
      "server_id": "84d5dd05-2977-4e37-8409-cf0b027f6a5b"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
