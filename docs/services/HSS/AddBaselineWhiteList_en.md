# AddBaselineWhiteList

This API is used to add baseline whitelists.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/baseline/whitelist`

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
  --os_type
    required    string    body    OSs that support baseline check
    - Linux
    - Windows
  --rule_type
    required    string    body    Rule scope of the baseline check whitelist.
    - **specific_host**
    - **all_host**
  --description
    optional    string    body    Baseline whitelist remarks
  --host_id_list.[N]
    optional    array<string>    body    If **rule_type** is set to **specific_host**, this field is the list of server IDs to be added to the whitelist. If **rule_type** is set to **all_host**, this field is unavailable.
  --rule_list.[N].check_type
    optional    string    body    Baseline name of the baseline check.
  --rule_list.[N].index_version
    optional    string    body    Check item ID of the baseline check.
  --rule_list.[N].standard
    optional    string    body    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
      - cis_standard: general security standard
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS AddBaselineWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS AddBaselineWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "Baseline whitelist remarks",
    "host_id_list": [
      {}
    ],
    "os_type": "Linux",
    "rule_list": [
      {
        "check_type": "HCE1.1",
        "index_version": "4.1",
        "standard": "cn_standard"
      }
    ],
    "rule_type": "all_host"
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
hcloud HSS AddBaselineWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
