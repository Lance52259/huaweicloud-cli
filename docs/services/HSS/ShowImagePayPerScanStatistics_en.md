# ShowImagePayPerScanStatistics

This API is used to query pay-per-use scan statistics for images.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/pay-per-scan/statistics`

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
hcloud HSS ShowImagePayPerScanStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  repository_scan_num
    integer    Number of successful repository image scans
  cicd_scan_num
    integer    Number of successful CICD image scans
  free_quota_num
    integer    Free Scans
  already_given
    boolean    Whether Free Times Have Been Rewarded
  image_free_quota
    integer    Rewarded times for logging in to the container image page
  high_risk.local
    integer    Local image
  high_risk.registriy
    integer    Repository Image (Discarded. Use registry instead.)
  high_risk.registry
    integer    Repository image
  high_risk.cicd
    integer    cicd image
  has_risk.local
    integer    Local image
  has_risk.registriy
    integer    Repository Image (Discarded. Use registry instead.)
  has_risk.registry
    integer    Repository image
  has_risk.cicd
    integer    cicd image
  total.local
    integer    Local image
  total.registriy
    integer    Repository Image (Discarded. Use registry instead.)
  total.registry
    integer    Repository image
  total.cicd
    integer    cicd image
  unscan.local
    integer    Local image
  unscan.registriy
    integer    Repository Image (Discarded. Use registry instead.)
  unscan.registry
    integer    Repository image
  unscan.cicd
    integer    cicd image
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "already_given": true,
  "cicd_scan_num": 10,
  "free_quota_num": 2,
  "has_risk": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "high_risk": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "image_free_quota": 10,
  "repository_scan_num": 5,
  "total": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  },
  "unscan": {
    "cicd": 0,
    "local": 1,
    "registriy": 1,
    "registry": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
