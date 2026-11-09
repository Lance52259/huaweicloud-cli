# ModifyImageScanPolicy

This API is used to modify a periodic scan policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/image/scanner-policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ModifyImageScanPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ModifyImageScanPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enabled": false,
    "rate_limit": 0,
    "registry_info": [
      {
        "registry_id": "id",
        "registry_name": "name",
        "registry_type": "Harbor"
      }
    ],
    "scan_cycle": 3,
    "scan_scope": 16777215,
    "time_scope": 180
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ModifyImageScanPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
