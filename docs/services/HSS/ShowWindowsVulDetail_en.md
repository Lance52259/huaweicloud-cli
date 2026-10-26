# ShowWindowsVulDetail

This API is used to query basic information about Windows vulnerabilities.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/windows-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vul_id
    required    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 256 characters
    
    **Default Value**
    N/A
  --cve_id
    optional    string    query    **Definition**
    CVE ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 128 characters
    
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
  --handle_status
    optional    string    query    **Definition**
    Vulnerability handling status.
    **Constraints**
    N/A
    **Range**
    - **handled**
    - **unhandled**
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowWindowsVulDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowWindowsVulDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cve_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1,
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowWindowsVulDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of records.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    The value can contain 1 to 32 characters.
  data_list.[N].cve_name
    string    **Definition**
    CVE vulnerability name.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].cvss_version
    string    **Definition**
    CVS score version.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].cvss_vector
    string    **Definition**
    Attack vector.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cve_solution
    string    **Definition**
    CVE fixing suggestion.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cve_affect
    string    **Definition**
    CVE vulnerability severity.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cve_affect_description
    string    **Definition**
    Description of the CVE vulnerability severity.
    **Range**
    The value can contain 0 to 4,096 characters.
  data_list.[N].cve_type
    string    **Definition**
    CVE vulnerability type.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cve_type_description
    string    **Definition**
    Description of a CVE vulnerability type.
    **Range**
    The value can contain 0 to 4,096 characters.
  data_list.[N].cve_level
    string    **Definition**
    Severity.
    **Range**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].cvss
    number    **Definition**
    CVS score.
    **Range**
    Minimum value:0; maximum value: 10
  data_list.[N].public_time
    integer    **Definition**
    Vulnerability disclosure time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].description
    string    **Definition**
    CVE vulnerability description.
    **Range**
    The value can contain 0 to 65,535 characters.
  data_list.[N].hosts_num.important
    integer    **Definition**
    Number of important servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].hosts_num.common
    integer    **Definition**
    Number of common servers.
    **Range**
    The value range is 0 to 10,000.
  data_list.[N].hosts_num.test
    integer    **Definition**
    Number of test servers.
    **Range**
    The value range is 0 to 10,000.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cve_affect": "Remote Limited Command Execution (RLCE)",
      "cve_affect_description": "Attackers can remotely execute system commands within a specified range. This command may be a repacked command and can run only specified restricted commands. Alternatively, the user who runs the command does not have sufficient permissions, and can only run specified commands.",
      "cve_id": "CVE-2020-26144",
      "cve_level": "Medium",
      "cve_name": "Improper input validation vulnerability",
      "cve_solution": "A patch has been released on the official website. Please visit the official website immediately.",
      "cve_type": "Improper input verification",
      "cve_type_description": "When receiving input data, the program does not check or incorrectly checks the data integrity, correctness, and validity required by the functional logic layer (for example, valid value range, parameter position, parameter existence, syntax format, and consistency check of the same and duplicate content). As a result, it cannot be ensured that the input data is valid and secure when being processed in the code or communicating with other components.",
      "cvss": 6.5,
      "cvss_vector": "CVSS:3.1/AV:A/AC:L/PR:N/UI:N/S:U/C:N/I:H/A:N",
      "cvss_version": "3.1",
      "description": "The software has an input verification error vulnerability.",
      "hosts_num": {
        "common": 5,
        "important": 0,
        "test": 0
      },
      "public_time": 1620732784000
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
