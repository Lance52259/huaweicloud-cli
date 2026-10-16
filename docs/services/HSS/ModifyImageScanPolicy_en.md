# ModifyImageScanPolicy

This API is used to modify a periodic scan policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/image/scanner-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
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
  --enabled
    required    boolean    body    Scheduled Scan Policy Switch
  --rate_limit
    required    integer    body    Scanning speed limit (unit: number/h | 0): not limited
  --registry_info.[N].registry_id
    required    string    body    Image repository ID.
  --registry_info.[N].registry_name
    required    string    body    Image repository name.
  --registry_info.[N].registry_type
    required    string    body    Image repository type | SwrPrivate: SWR private SwrShared: SWR shared SwrEnterprise: SWR enterprise Harbor: Harbor repository Jfrog: jfrog repository Other: other repositories
  --scan_cycle
    required    integer    body    Scheduled scanning period | 3 Every three days 7 Every week 14 Every two weeks
  --scan_scope
    required    integer    body    Scanning risk type | 0: none; 0x7fffffff: all; 0x000f0000: vulnerability; 0x0000f000: baseline check; 0x00000f00: malicious file; 0x000000f0: sensitive information; 0x0000000f: software compliance
  --time_scope
    required    integer    body    Time range unit: day | 0 All images 1 3 7
```

## Examples

1. Run `hcloud HSS ModifyImageScanPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ModifyImageScanPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enabled": true,
    "rate_limit": 1,
    "registry_info": [
      {
        "registry_id": "value",
        "registry_name": "value",
        "registry_type": "value"
      }
    ],
    "scan_cycle": 1,
    "scan_scope": 1,
    "time_scope": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ModifyImageScanPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
