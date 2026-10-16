# ShowAntivirusFreeQuota

This API is used to query the number of free virus scans.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/antivirus/pay-per-scan/free-quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud HSS ShowAntivirusFreeQuota --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  free_quota
    integer    Number of free virus scans
  occupied_free_quota
    integer    Number of free scans occupied by the current scan job
  antivirus_already_given
    boolean    Whether the free virus scan times have been rewarded on the virus scan screen.
  antivirus_free_quota
    integer    Free times that should be rewarded on the virus scan page
  report_already_given
    boolean    Whether the free times have been rewarded on the monthly report page
  report_free_quota
    integer    Number of free times that should be rewarded on the monthly report page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "antivirus_already_given": true,
  "antivirus_free_quota": 2,
  "free_quota": 1,
  "occupied_free_quota": 0,
  "report_already_given": false,
  "report_free_quota": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
