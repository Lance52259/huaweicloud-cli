# ListIacFiles

This API is used to obtain the IAC file list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container/iac/files`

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
  --scan_type
    required    string    query    **Definition**
    Scan mode.
    **Constraints**
    N/A
    **Range**
    - manual_scan: manual scan
    - cicd_scan: cicd scan
    **Default Value**
    N/A
  --cicd_id
    optional    string    query    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --cicd_name
    optional    string    query    **Definition**
    CI/CD name.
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
  --file_id
    optional    string    query    **Definition**
    File ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    
    **Default Value**
    N/A
  --file_name
    optional    string    query    **Definition**
    File name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    
    **Default Value**
    N/A
  --file_type
    optional    string    query    **Definition**
    File type.
    **Constraints**
    N/A
    **Range**
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
    
    **Default Value**
    N/A
  --risky
    optional    boolean    query    **Definition**
    Are there any risks?
    **Constraints**
    N/A
    **Range**
    - true: yes
    - false: no
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListIacFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListIacFiles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cicd_id": "value",
    "cicd_name": "value",
    "enterprise_project_id": "value",
    "file_id": "value",
    "file_name": "value",
    "file_type": "value",
    "limit": 1,
    "offset": 1,
    "risky": true,
    "scan_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListIacFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total files.
  data_list.[N].file_id
    string    **Definition**
    File ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    **Default Value**
    N/A
  data_list.[N].file_name
    string    **Definition**
    File name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 512 characters.
    **Default Value**
    N/A
  data_list.[N].file_type
    string    **Definition**
    File type.
    **Constraints**
    N/A
    **Range**
    - **dockerfile**: Dockerfile file
    - **k8s_yaml**: Kubernetes YAML file
    
    **Default Value**
    N/A
  data_list.[N].risky
    boolean    **Definition**
    Are there any risks?
    **Constraints**
    N/A
    **Range**
    - true: yes
    - false: no
    **Default Value**
    N/A
  data_list.[N].risk_num
    integer    Number of risk items
  data_list.[N].first_scan_time
    integer    First scanned
  data_list.[N].last_scan_time
    integer    Last scanned
  data_list.[N].upload_file_time
    integer    File Upload Time
  data_list.[N].cicd_id
    string    **Definition**
    CICD ID
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].cicd_name
    string    **Definition**
    CI/CD name
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    N/A
  data_list.[N].scan_type
    string    **Definition**
    Scan mode.
    **Constraints**
    N/A
    **Range**
    - manual_scan: manual scan
    - cicd_scan: cicd scan
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "file_id": "d8xxxx05-8xx5-4xx0-9xx6-c3dbxxxxxxac",
      "file_name": "fileName",
      "file_type": "k8s_yaml",
      "first_scan_time": 1745311451000,
      "last_scan_time": 1745311451000,
      "risk_num": 10,
      "risky": true,
      "upload_file_time": 1745311451000
    }
  ],
  "total_num": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
