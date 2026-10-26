# DeleteDashboard

This API is used to delete a dashboard.

- Service: AOM (AOM)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/aom/dashboards/{{dashboard_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. For details, see [Obtaining an Enterprise Project ID](aom_04_0024.xml).
    - To delete the instances in an enterprise project, enter the enterprise project ID.
    - If this parameter is not specified, the instances in enterprise project **0** are deleted by default.
  --dashboard_id
    required    string    path    Dashboard ID.
```

## Examples

```bash
hcloud AOM DeleteDashboard/v2 --cli-profile=profileName --project_id=value --dashboard_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
