# DeleteDashboardsFolder

This API is used to delete a dashboard group.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/aom/dashboards-folder/{{folder_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To delete the instances in an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the instances in enterprise project **0** are deleted by default.
  --folder_id
    required    string    path    Dashboard group ID.
  --delete_all
    required    boolean    query    Whether to delete dashboards in a dashboard group.
```

## Examples

```bash
hcloud AOM DeleteDashboardsFolder/v2 --cli-profile=profileName --project_id=value --folder_id=value --delete_all=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
