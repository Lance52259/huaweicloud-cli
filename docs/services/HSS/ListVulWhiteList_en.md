# ListVulWhiteList

This API is used to query the vulnerability whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/white-lists`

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
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 256 characters.
    **Default Value**
    N/A
  --vul_type
    optional    string    query    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListVulWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListVulWhiteList --skeleton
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
    "vul_name": "value",
    "vul_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListVulWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].id
    string    **Definition**
    Whitelist ID.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].vul_type
    string    **Definition**
    Vulnerability type.
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
      - **web_cms**: Web-CMS vulnerabilities
      - **app_vul**: application vulnerabilities
  data_list.[N].cves.[N].cve_id
    string    **Definition**
    cve id
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].cves.[N].cvss
    number    **Definition**
    CVSS score of CVE
    **Range**
    Minimum value:0; maximum value: 10
  data_list.[N].rule_type
    string    **Definition**
    Whitelist rule type.
    **Range**
    - all_host: The whitelist applies to all servers.
    - specific_host: The whitelist is applied to a specified server.
  data_list.[N].hosts.[N].host_id
    string    **Definition**
    Server ID
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].hosts.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].description
    string    **Definition**
    Description of a whitelist
    **Range**
    Length: 0 to 1,000 characters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cves": [
        {
          "cve_id": "CVE-2020-27068",
          "cvss": 9.8
        },
        {
          "cve_id": "CVE-2020-36322",
          "cvss": 5.5
        },
        {
          "cve_id": "CVE-2020-36386",
          "cvss": 7.1
        }
      ],
      "description": "",
      "hosts": [
        {
          "host_id": "host_id",
          "host_name": "host_name"
        },
        {
          "host_id": "host_id",
          "host_name": "ecs-ubuntu-abc123"
        }
      ],
      "id": "576a1dac-d3ba-4aa6-8725-3eb2ca83172e",
      "rule_type": "specific_host",
      "vul_id": "EulerOS-SA-2022-1171",
      "vul_name": "EulerOS-SA-2022-1171 Important: kernel security update",
      "vul_type": "linux_vul"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
