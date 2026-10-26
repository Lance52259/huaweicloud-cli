# ListGeneralImageVuls

This API is used to view the vulnerabilities of all image types.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/images/vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --handle_status
    required    string    query    **Definition**
    Vulnerability handling status.
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    - **cicd**: CI/CD image
    - **cluster**: cluster image
    
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Vulnerability type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
    - **app_vul**: application vulnerabilities
    
    **Default Value**
    N/A
  --cluster_id
    optional    string    query    **Definition**
    Cluster ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --cve_id
    optional    string    query    **Definition**
    Vulnerability ID
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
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
  --label_list
    optional    array<string>    query    **Definition**
    Vulnerability tag list.
    **Range**
    Minimum value: **0**; maximum value: **10**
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
  --severity_level
    optional    string    query    **Definition**
    Vulnerability risk level.
    **Constraints**
    N/A
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
    
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Vulnerability status.
    **Constraints**
    N/A
    **Range**
    - **vul_status_unfix**: not fixed
    - **vul_status_ignored**: ignored
    **Default Value**
    N/A
  --vul_id
    optional    string    query    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --vul_name
    optional    string    query    **Definition**
    Vulnerability name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListGeneralImageVuls --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListGeneralImageVuls --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cve_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "image_type": "value",
    "label_list": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value",
    "vul_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListGeneralImageVuls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].vul_name
    string    **Definition**
    Vulnerability name.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].vul_id
    string    **Definition**
    Vulnerability ID.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].type
    string    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
    - **app_vul**: application vulnerabilities
    **Default Value**
    N/A
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **local_image**: local image
    - **registry**: repository image
    - **cicd**: CI/CD image
    - **cluster**: cluster image
    **Default Value**
    N/A
  data_list.[N].label_list.[N]
    array<string>    **Definition**
    Vulnerability tag list.
    **Range**
    Minimum value:0; maximum value: 10
  data_list.[N].severity_level
    string    **Definition**
    Vulnerability risk level.
    **Constraints**
    N/A
    **Range**
    - **Critical**
    - **High**
    - **Medium**
    - **Low**
    **Default Value**
    N/A
  data_list.[N].image_num
    integer    **Definition**
    Total number of affected images.
    **Range**
    The value can contain 0 to 2,147,483,547 characters.
  data_list.[N].cve_list.[N].cve_id
    string    **Definition**
    CVE ID
    **Range**
    Length: 1 to 32 characters
  data_list.[N].cve_list.[N].cvss
    number    **Definition**
    CVSS score.
    **Range**
    The value can contain 1 to 10 characters.
  data_list.[N].max_cvss_score
    number    **Definition**
    Maximum CVSS score of the image.
    **Range**
    The value can contain 0 to 10 characters.
  data_list.[N].scan_time
    integer    **Definition**
    Latest scan time, in ms.
    **Range**
    The value can contain 0 to 4070880000000 characters.
  data_list.[N].description
    string    **Definition**
    Vulnerability description.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].url
    string    **Definition**
    Vulnerability fixing reference link.
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].solution_detail
    string    **Definition**
    Suggestion
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].cluster_num
    integer    **Definition**
    Total number of affected clusters
    **Range**
    The value can contain 0 to 2,147,483,547 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cve_list": [
        {
          "cve_id": "CVE-2013-7397",
          "cvss": 4.3
        }
      ],
      "description": "xxx",
      "image_num": 1,
      "image_type": "local",
      "label_list": [
        "Remote network attack."
      ],
      "scan_time": 1736476402048,
      "severity_level": "High",
      "solution_detail": "Formal rectification solution",
      "type": "app_vul",
      "url": "https://bitbucket.org/asomov/snakeyaml/issues/377/allow-configuration-for-preventing-billion\\",
      "vul_id": "HCVD-APP-CVE-2013-7397",
      "vul_name": "CVE-2013-7397"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
