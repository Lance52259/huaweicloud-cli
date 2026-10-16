# ShowPublishableApp

Queries publishable applications in an application group.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-groups/{{app_group_id}}/publishable-app`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
```

## Examples

```bash
hcloud WorkspaceApp ShowPublishableApp --cli-profile=profileName --project_id=value --app_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  group_images.[N]
    array<string>    Image IDs in a group.
  items.[N]
    array<string>    Publishable application.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "group_images": [
    "ad38efc4-113d-4ddc-bdbe-679fa50f0a58"
  ],
  "items": [
    {
      "command_param": "",
      "description": "",
      "execute_path": "C:\\Program Files (x86)\\Internet Explorer\\iexplore.exe",
      "icon_index": 0,
      "icon_path": "C:\\Program Files (x86)\\Internet Explorer\\iexplore.exe",
      "name": "Internet Explorer (x86)",
      "publishable": true,
      "publisher": "Microsoft Corporation",
      "source_image_ids": [
        "ad38efc4-113d-4ddc-bdbe-679fa50f0a58"
      ],
      "version": "11.0.14393.0",
      "work_path": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
