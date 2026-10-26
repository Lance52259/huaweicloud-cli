# ListImageVulnerabilities

This API is used to query image vulnerability information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/{{image_id}}/vulnerabilities`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_name
    required    string    query    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_type
    required    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: private image repository
    - **shared_image**: shared image repository
    - **instance_image**: enterprise image
    - **cicd **: CI/CD image
    - **harbor**: Harbor repository image
    - **jfrog**: JFrog repository image
    
    **Default Value**
    N/A
  --namespace
    required    string    query    **Definition**
    Organization name
    **Constraints**
    N/A
    **Range**
    The value contains 0 to 64 characters.
    **Default Value**
    N/A
  --tag_name
    required    string    query    **Definition**
    Image tag name.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
  --app_name
    optional    string    query    **Definition**
    Software
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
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
    Handling Status
    **Constraints**
    N/A
    **Range**
    - **unhandled**
    - **handled**
    
    **Default Value**
    N/A
  --instance_id
    optional    string    query    **Definition**
    Enterprise repository instance ID. This parameter can be specified for the enterprise edition SWR.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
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
  --repair_necessity
    optional    string    query    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    - **immediate_repair**: high risk
    - **delay_repair**: medium risk
    - **not_needed_repair**: low risk
    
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
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageVulnerabilities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageVulnerabilities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "image_name": "value",
    "image_type": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "repair_necessity": "value",
    "tag_name": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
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
    Vulnerability ID
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].repair_necessity
    string    **Definition**
    Severity.
    **Range**
    - **immediate_repair**: high risk
    - **delay_repair**: medium risk
    - **not_needed_repair**: low risk
  data_list.[N].description
    string    **Definition**
    Vulnerability Description
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].position
    string    **Definition**
    Image where a vulnerability exists
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_name
    string    **Definition**
    Vulnerability software name
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].app_path
    string    **Definition**
    Path of the application software. (This field is available only for application vulnerabilities.)
    **Range**
    The value can contain 1 to 512 characters.
  data_list.[N].version
    string    **Definition**
    Version
    **Range**
    The value can contain 0 to 128 characters.
  data_list.[N].solution
    string    **Definition**
    Solution
    **Range**
    The value can contain 0 to 256 characters.
  data_list.[N].url
    string    **Definition**
    Patch address.
    **Range**
    The value can contain 0 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_name": "xz-lib",
      "description": "online",
      "position": "sha256:74ddd0ec08fa43dXXXX",
      "repair_necessity": "delay_repair",
      "solution": "To upgrade the affected software",
      "url": "https://access.redhat.com/errata/RHSAXXX",
      "version": "5.2.4-3.el8",
      "vul_id": "RHSA-2022:49XX"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
