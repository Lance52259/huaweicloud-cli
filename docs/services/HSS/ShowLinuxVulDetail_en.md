# ShowLinuxVulDetail

This API is used to collect basic Linux vulnerability info.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/linux-detail`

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
  --vul_id
    required    string    query    **Definition**
    Vulnerability Patch No.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --cve_id
    optional    string    query    **Definition**
    Vulnerability ID
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 32 characters.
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
    - **unhandled**
    - **handled**
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowLinuxVulDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowLinuxVulDetail --skeleton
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
hcloud HSS ShowLinuxVulDetail --cli-profile=profileName --cli-jsonInput=request.json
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
    Vulnerability ID
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].cve_name
    string    **Definition**
    CVE vulnerability name.
    **Range**
    The value can contain 0 to 512 characters.
  data_list.[N].cvss_vector
    string    **Definition**
    Attack vector.
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].cve_solution
    string    **Definition**
    CVE fixing suggestion.
    **Range**
    The value can contain 0 to 4,096 characters.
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
    CVE severity.
    **Range**
    - **Low**
    - **Medium**
    - **High**
  data_list.[N].cvss
    number    **Definition**
    Vulnerability score.
    **Range**
    Minimum value:0; maximum value: 10
  data_list.[N].cvss_version
    string    **Definition**
    CVS score version.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability description.
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].public_time
    integer    **Definition**
    Disclosure time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].cnvd_id
    string    **Definition**
    CNVD ID
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].cnnvd_id
    string    **Definition**
    CNNVD ID
    **Range**
    The value can contain 0 to 32 characters.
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
      "cnnvd_id": "CNNVD-202304-1201",
      "cve_id": "CVE-2023-2004",
      "cve_level": "Medium",
      "cve_name": "FreeType security vulnerability",
      "cve_solution": "Formal rectification solution\n1. Procedure\nBecause the CVE ID has been withdrawn, the vulnerability details and fixing solution may be unavailable. You are advised to periodically check the FreeType official website and related security notices to obtain the latest security updates and patches. If a patch for this vulnerability is released for FreeType, perform the following steps to fix the vulnerability:\n\n   a. Visit the FreeType official website or security notice page to download the latest patch or update.\n   b. Follow the official installation instructions to apply the patch or update to your FreeType library.\n   c. Recompile and deploy related applications to ensure that the patched FreeType library is used.\n\n2. Workarounds:\nTo prevent similar vulnerabilities in the future, the following best practices are recommended:\n\n   a. Regularly monitor security notices of FreeType and other dependent libraries and apply security patches in a timely manner.\n   b. Use automation tools to periodically scan known vulnerabilities in the project dependency library.\n   c. Strictly comply with secure coding specifications during development to avoid introducing common security vulnerabilities.\n   d. For critical systems, consider using multi-layer defense policies, such as intrusion detection systems and application firewalls, to add an additional layer of security.\n\nRestart the service and system. You do not need to restart the system.\n\n",
      "cve_type": "Security defect.",
      "cve_type_description": "Security defects refer to security risks of software programs or hardware devices caused by coding defects or configuration problems. A security defect is a general term for all vulnerability types, that is, all vulnerability types can be referred to as security defects.",
      "cvss": 4.4,
      "cvss_vector": "CVSS:3.0/AV:L/AC:L/PR:L/UI:N/S:U/C:N/I:L/A:L",
      "cvss_version": "3.0",
      "description": "FreeType is an open-source font rendering library written in C.\n\nThe CVE ID has been withdrawn.",
      "hosts_num": {
        "common": 1,
        "important": 0,
        "test": 0
      },
      "public_time": 1681476566000
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
