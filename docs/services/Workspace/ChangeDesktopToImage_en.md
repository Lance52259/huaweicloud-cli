# ChangeDesktopToImage

Converts a desktop to an image.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/desktop-to-image`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ChangeDesktopToImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ChangeDesktopToImage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_id": "value",
    "enterprise_project_id": "value",
    "execute_sysprep": true,
    "image_description": "value",
    "image_name": "value",
    "image_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "is_clear_data": true,
    "max_ram": "value",
    "min_ram": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ChangeDesktopToImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
