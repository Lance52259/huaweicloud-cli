# ListBaselineWhiteLists

This API is used to query the baseline whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/whitelists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --check_rule_name
    optional    string    query    This API is used to query the name of baseline check items.
  --description
    optional    string    query    Remarks of the baseline check whitelist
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
    optional    string    query    OSs that support baseline check
    - Linux
    - Windows
  --rule_type
    optional    string    query    Rule scope of the baseline check whitelist.
    - **specific_host**
    - **all_host**
  --tag
    optional    string    query    Check type of items in the baseline check.
    - Access control
    - Service configuration
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListBaselineWhiteLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListBaselineWhiteLists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_rule_name": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "rule_type": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListBaselineWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of baseline whitelists
  data_list.[N].id
    string    Baseline Whitelist ID
  data_list.[N].rule_type
    string    Rule scope of the baseline check whitelist.
    - **specific_host**
    - **all_host**
  data_list.[N].os_type
    string    Operating system for baseline check
    - Linux
    - Windows
  data_list.[N].index_version
    string    ID of the baseline check item.
  data_list.[N].check_type
    string    Name of the baseline to be checked.
  data_list.[N].standard
    string    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
      - cis_standard: common security standard
  data_list.[N].tag
    string    Check type of the check item in the baseline check.
    - Access control
    - Service configuration
  data_list.[N].check_rule_name
    string    Name of the check item in the baseline check.
  data_list.[N].description
    string    Baseline whitelist remarks
  tag_list.[N]
    array<string>    Check types of check items in the baseline check
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "check_rule_name": "Rule: Access control A",
      "check_type": "HCE1.1",
      "description": "Baseline whitelist A",
      "id": "00bd5209-d8df-43af-bf91-5c0cfc965a1a",
      "index_version": "4.1",
      "os_type": "Linux",
      "rule_type": "specific_host",
      "standard": "cn_standard",
      "tag": "Access control"
    },
    {
      "check_rule_name": "Rule: Service configuration B",
      "check_type": "windows2012",
      "description": "Baseline whitelist A",
      "id": "01e7a09c-99ff-4418-b960-6b198e814c72",
      "index_version": "4.2",
      "os_type": "Windows",
      "rule_type": "all_host",
      "standard": "cn_standard",
      "tag": "Service Configuration"
    }
  ],
  "tag_list": [
    "Access control",
    "Service Configuration"
  ],
  "total_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
