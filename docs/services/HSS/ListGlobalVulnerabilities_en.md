# ListGlobalVulnerabilities

This API is used to query user vulnerability information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/vulnerabilities`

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
  --repair_necessity
    optional    string    query    **Definition**
    Repair urgency.
    **Range**
    - immediate_repair: The fault must be rectified as soon as possible.
    - delay_repair: The problem can be fixed later.
    - not_needed_repair: The problem does not need to be fixed.
    
    **Constraints**
    N/A
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
    - **app_vul**: application vulnerabilities
    
    **Default Value**
    N/A
  --vul_id
    optional    string    query    **Definition**
    Vulnerability ID (fuzzy search supported)
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListGlobalVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListGlobalVulnerabilities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "repair_necessity": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListGlobalVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of vulnerabilities.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].vul_name
    string    Vulnerability
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].repair_necessity
    string    **Definition**
    Repair urgency.
    **Range**
    - **immediate_repair**: The problem must be rectified as soon as possible.
    - **delay_repair**: The problem can be fixed later.
    - **not_needed_repair**: The problem does not need to be fixed.
  data_list.[N].decription
    string    **Definition**
    Vulnerability description (discarded. Use description instead.)
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability Description
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].solution
    string    **Definition**
    Solution.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].url
    string    **Definition**
    URL.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].history_number
    integer    **Definition**
    Number of historically affected images.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].undeal_number
    integer    **Definition**
    Format of an unhandled image.
    **Range**
    Value range: 0 to 65,535
  data_list.[N].data_list.[N].cve_id
    string    **Definition**
    CVE id
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].data_list.[N].cvss_score
    number    **Definition**
    CVSS score.
    **Range**
    The value range is 0 to 100.
  data_list.[N].data_list.[N].publish_time
    integer    **Definition**
    CVE release time, in ms.
    **Range**
    The value range is 0 to 3,857,960,855,552.
  data_list.[N].data_list.[N].description
    string    **Definition**
    CVE description.
    **Range**
    The value can contain 0 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "data_list": [
        {
          "cve_id": "cve_id"
        }
      ],
      "repair_necessity": "immediate_repair",
      "vul_id": "vul_id",
      "vul_name": "vul_name"
    }
  ],
  "total_num": 16
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
