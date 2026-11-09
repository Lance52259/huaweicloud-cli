# ChangeDesktopToImage

Converts a desktop to an image.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/desktop-to-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    body    Instance ID of the desktop used to create an image.
  --image_name
    required    string    body    Image name.
  --enterprise_project_id
    optional    string    body    The enterprise project to which the image belongs. If the value is **0** or left blank, the image belongs to the default enterprise project. If the value is a UUID, the image belongs to the enterprise project corresponding to the UUID.
  --execute_sysprep
    optional    boolean    body    Whether to perform system encapsulation.
  --image_description
    optional    string    body    Image description.
  --image_tags.[N].key
    optional    string    body    Tag key.
  --image_tags.[N].value
    optional    string    body    Tag value.
  --is_clear_data
    optional    boolean    body    This field is used to determine whether to delete user information when the image is not encapsulated. The default value is **false**. **false**: User information will not be deleted. **true**: User information will be deleted.
  --max_ram
    optional    string    body    Maximum memory size (MB) allowed by the image.
  --min_ram
    optional    string    body    Minimum memory size (MB) allowed by the image. The default value is **0**, indicating that the memory size is not restricted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ChangeDesktopToImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ChangeDesktopToImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desktop_id": "string",
    "enterprise_project_id": "string",
    "execute_sysprep": true,
    "image_description": "string",
    "image_name": "string",
    "image_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "is_clear_data": true,
    "max_ram": "string",
    "min_ram": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ChangeDesktopToImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the desktop-to-image conversion task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
