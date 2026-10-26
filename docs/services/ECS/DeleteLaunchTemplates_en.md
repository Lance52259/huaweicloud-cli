# DeleteLaunchTemplates

Delete a launch template. Delete a launch template and all versions under the template.

- Service: ECS (ECS)
- API Version: v2
- Request: `DELETE /v3/{{project_id}}/launch-templates/{{launch_template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --launch_template_id
    required    string    path    模板ID。
```

## Examples

```bash
hcloud ECS DeleteLaunchTemplates --cli-profile=profileName --project_id=value --launch_template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
