# DeleteAlarmTemplate

This API is used to delete a custom alarm template based on the template ID.

- Service: CES (CES)
- API Version: v1
- Request: `DELETE /V1.0/{{project_id}}/alarm-template/{{template_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    **Definition**
    ID of the custom alarm template, for example, **at1603330892378wkDm77y6B**.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and allows a maximum of 64 characters. It can contain letters and digits.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CES DeleteAlarmTemplate/v1 --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
