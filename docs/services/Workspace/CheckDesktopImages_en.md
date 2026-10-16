# CheckDesktopImages

Checks whether the desktop image of a specified desktop exists. If the desktop image exists, the corresponding image ID is returned; otherwise, no image ID is returned.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/check-images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids.[N]
    optional    array<string>    body    IDs of desktops on which operations are performed.
```

## Examples

1. Run `hcloud Workspace CheckDesktopImages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CheckDesktopImages --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CheckDesktopImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  image_infos.[N].desktop_id
    string    Desktop ID.
  image_infos.[N].image_id
    string    Image ID.
  image_infos.[N].image_name
    string    Image name.
  image_infos.[N].image_type
    string    Image type.
  image_infos.[N].os_type
    string    Image system type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "image_infos": [
    {
      "desktop_id": "0730042a-b9c7-4279-bb24-d3fd299a2efe",
      "image_id": "b669106a-1395-4f24-92af-d884c227e558",
      "image_type": "market",
      "os_type": "Windows"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
