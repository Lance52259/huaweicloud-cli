# ShowCmsVulDetail

This API is used to gather basic web-CMS vulnerability data.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vulnerability/cms-detail`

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

Run `hcloud HSS ShowCmsVulDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowCmsVulDetail --skeleton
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
hcloud HSS ShowCmsVulDetail --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability Patch No.
    **Range**
    The value contains 0 to 256 characters.
  data_list.[N].app
    string    **Definition**
    Software name.
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].name_zh
    string    **Definition**
    Chinese name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].name_en
    string    **Definition**
    English name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].public_time
    integer    **Definition**
    Disclosure time.
    **Range**
    Minimum value: 0; maximum value: 2^63-1
  data_list.[N].vulLabel_zh
    string    **Definition**
    Vulnerability label name (Chinese)
    **Range**
    You can enter 0 to 64 characters.
  data_list.[N].vulLabel_en
    string    **Definition**
    Vulnerability label name (English)
    **Range**
    You can enter 0 to 64 characters.
  data_list.[N].repair_necessity
    integer    **Definition**
    Whether fixing is required.
    **Range**
    1: high
    2: medium
    3: low
  data_list.[N].severity_level
    string    **Definition**
    Whether fixing is required.
    **Range**
    - **Low**
    - **Medium**
    - **High**
    - **Critical**
  data_list.[N].description_zh
    string    **Definition**
    CVE Vulnerability Description (Chinese)
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].description_en
    string    **Definition**
    CVE vulnerability description in English
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].solution_zh
    string    **Definition**
    CVE Vulnerability Fixing Suggestion (Chinese)
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].solution_en
    string    **Definition**
    CVE Vulnerability Fixing Suggestion (En)
    **Range**
    The value contains 0 to 1,024 characters.
  data_list.[N].cve_id
    string    **Definition**
    Vulnerability ID
    **Range**
    The value can contain 0 to 255 characters.
  data_list.[N].cve_score
    number    **Definition**
    CVE score
    **Range**
    Minimum value:0; maximum value: 10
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
  data_list.[N].bugtraq_id
    string    **Definition**
    Bugtraq ID
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].suffix_path
    string    **Definition**
    Suffix Path
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].md5
    string    **Definition**
    md5
    **Range**
    The value can contain 0 to 32 characters.
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].tags_zh
    string    **Definition**
    Vulnerability label name (Chinese)
    **Range**
    You can enter 0 to 64 characters.
  data_list.[N].tags_en
    string    **Definition**
    Vulnerability label name (English)
    **Range**
    You can enter 0 to 64 characters.
  data_list.[N].patch_url
    string    **Definition**
    Patch address.
    **Range**
    The value can contain 0 to 512 characters.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app": "drupal",
      "bugtraq_id": "12345",
      "cnnvd_id": "CNNVD-202011-1691",
      "cnvd_id": "",
      "create_time": 1648437102326,
      "cve_affect": "GetShell",
      "cve_affect_description": "GetShell means that attackers can upload executable Trojan files to completely control the server system.",
      "cve_id": "CVE-2020-28948",
      "cve_level": "Medium",
      "cve_name": "Php Archive Tar unauthorized deserialization vulnerability.",
      "cve_score": 6.8,
      "cve_solution": "Solution:\\nA patch has been released to fix this security vulnerability. Click the link [https://github.com/pear/Archive_Tar/issues/33] to download and install it. This patch aims to solve specific security problems and ensure system security and stability. Before the installation, back up all key data and perform operations according to the official guide. After the installation, perform a comprehensive test to verify that the vulnerability has been completely fixed and ensure that other functions of the system are running properly. \\n\\nTemporary solution:\\n\\nConfigure Drupal to forbid users from upload compressed packages in .tar, .tar.gz, .bz2, and .tlz formats. You are advised to upgrade the Drupal to the latest version. For details, see the formal protection solution. \\n",
      "cve_type": "Deserialization",
      "cve_type_description": "The program deserializes untrusted data without fully checking whether the deserialized data trusted and secure, resulting in unexpected results.",
      "cvss": 7.8,
      "cvss_vector": "CVSS:3.1/AV:L/AC:L/PR:N/UI:R/S:U/C:H/I:H/A:H",
      "cvss_version": "3.1",
      "description": "Pear Archive_Tar is a PHP-based software developed by the PHP Extension and Application Repository (PEAR) team. It can create and extract tar packages. \\nArchive_Tar 1.4.10 and earlier versions have a security vulnerability. This vulnerability allows deserialization attacks because phar: is blocked but phar: is not.",
      "description_en": "Archive_Tar through 1.4.10 allows an unserialization attack because phar, is blocked but PHAR, is not blocked.",
      "description_zh": "Pear Archive_Tar is a PHP-based software developed by the PHP Extension and Application Repository (PEAR) team. It can create and extract tar packages. A security vulnerability exists in Archive_Tar 1.4.10 and earlier versions. This vulnerability allows deserialization attacks because phar: is blocked but PHAR: is not blocked.",
      "hosts_num": {
        "common": 1,
        "important": 0,
        "test": 0
      },
      "md5": "d41d8cd98f00b204e9800998ecf8427e",
      "name_en": "Deserialization of Untrusted Data vulnerability in drupal",
      "name_zh": "Untrusted data deserialization vulnerability in Drupal",
      "patch_url": "https://example.com/patch",
      "public_time": 1745311451000,
      "repair_necessity": 2,
      "severity_level": "Medium",
      "solution_en": "Install the latest version, If you are using Drupal 9.0, update to Drupal 9.0.9 If you are using Drupal 8.9, update to Drupa 8.9.10 If you are using Drupal 8.8 or earlier, update to Drupal 8.8.12 If you are using Drupal 7, update to Drupal 7.75 Downloa link, https://www.drupal.org/project/drupal/releases",
      "solution_zh": "Install the latest version. If Drupal 9.0 is used, upgrade it to 9.0.9 or later. If Drupal 8.9 is used, upgrade it to 8.9.10 or later. If Drupal 8.8 is used, upgrade it to 8.8.12 or later. If Drupal 7 is used, upgrade it to 7.75 or later. Download link: https://www.drupal.org/project/drupal/releases",
      "suffix_path": "/abc/abc.txt",
      "tags_en": "Exploited In The Wild,Exploit Disclosed,POC Disclosed",
      "tags_zh": "Exploited in the wild, EXP disclosed, and POC disclosed",
      "update_time": 1648437102326,
      "vulLabel_en": "label",
      "vulLabel_zh": "Tag",
      "vul_id": "HCVD-WEBCMS-2025-111111"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
