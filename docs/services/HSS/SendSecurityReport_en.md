# SendSecurityReport

This API is used to send security reports.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/report/sending`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --report_id
    required    integer    body    **Definition**
    Report ID.
    **Range**
    10 to 2,147,483,647 characters
  --report_sub_id
    required    integer    body    **Definition**
    Report sub ID.
    **Range**
    10 to 2,147,483,647 characters
```

## Examples

```bash
hcloud HSS SendSecurityReport --cli-profile=profileName --project_id=value --report_id=1 --report_sub_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
