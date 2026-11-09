# BatchExportBaselineTask

This API is used to export baseline checks for multiple image repositories (full exports supported). When exporting data for CI/CD images, set image_type as 'cicd'.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/baseline/export`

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
  --export_size
    required    integer    query    **Definition**
    Number of exported data records.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,147,483,647.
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
  --build_command_risk_level
    optional    string    body    **Definition**
    Risk level of a building instruction.
    **Constraints**
    N/A
    **Range**
    - **critical**
    - **high**
    - **medium**
    - **low**
    **Default Value**
    N/A
  --build_command_risk_name
    optional    string    body    **Definition**
    Name of a building instruction risk.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --build_command_rule_id_list.[N]
    optional    array<string>    body    **Definition**
    Risk detection rule ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 200 characters.
    **Default Value**
    N/A
  --cicd_name
    optional    string    body    **Definition**
    CI/CD name.
    **Constraints**
    N/A
    **Range**
    Length: 0 to 128 characters
    **Default Value**
    N/A
  --end_latest_scan_time
    optional    integer    body    **Definition**
    End date of the latest scan completion time, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
    **Default Value**
    N/A
  --end_latest_update_time
    optional    integer    body    **Definition**
    Creation end date, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
    **Default Value**
    N/A
  --has_container
    optional    boolean    body    **Definition**
    Whether there are containers.
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --has_malicious_file
    optional    boolean    body    **Definition**
    Whether there are malicious files
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --has_unsafe_setting
    optional    boolean    body    **Definition**
    Whether there are baseline checks.
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --has_vul
    optional    boolean    body    **Definition**
    Whether there are software vulnerabilities
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --image_id
    optional    string    body    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --image_id_list.[N]
    optional    array<string>    body    **Definition**
    Image ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_name
    optional    string    body    **Definition**
    Image
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --image_size
    optional    integer    body    **Definition**
    Image size
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2147483547
    **Default Value**
    N/A
  --image_type
    optional    string    body    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    - **private_image**: private image
    - **shared_image**: shared image
      - **local_image**: local image
      - **instance_image**: enterprise image
    - **harbor **: Harbor image
    - **jfrog **: Jfrog image
    - **cicd **: CI/CD image
    
    **Default Value**
    N/A
  --image_version
    optional    string    body    **Definition**
    Image tag name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --instance_id
    optional    string    body    **Definition**
    ID of an SWR Enterprise Edition instance.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --instance_name
    optional    string    body    **Definition**
    Enterprise image instance name
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 128 characters.
    **Default Value**
    N/A
  --latest_version
    optional    boolean    body    **Definition**
    Display latest image versions only
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --namespace
    optional    string    body    **Definition**
    Organization name. This parameter is available only for private and shared images.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 65,535 characters.
    **Default Value**
    N/A
  --operate_all
    optional    boolean    body    **Definition**
    If the value is **true**, all filter criteria can be queried.
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --risky
    optional    boolean    body    **Definition**
    Whether there are security risks
    **Constraints**
    N/A
    **Range**
    - **true**: yes.
    - **false**: no.
    **Default Value**
    N/A
  --scan_status
    optional    string    body    **Definition**
    Scan status
    **Constraints**
    N/A
    **Range**
    - **unscan**: not scanned
    - **success**: The scan is complete.
    - **scanning**
    - **failed**: The scan failed.
    - **download_failed**: The download failed.
    - **image_oversized**: The image is too large.
    
    **Default Value**
    N/A
  --severity_level
    optional    string    body    **Definition**
    Image risk level, which is displayed after the image scan is complete.
    **Constraints**
    N/A
    **Range**
    - **Security**
    - **Low**
    - **Medium**
    - **High**
    **Default Value**
    N/A
  --start_latest_scan_time
    optional    integer    body    **Definition**
    The start time of latest scan completion, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
    **Default Value**
    N/A
  --start_latest_update_time
    optional    integer    body    **Definition**
    Creation start date, in ms.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 2,147,483,547
    **Default Value**
    N/A
  --vul_id_list.[N]
    optional    array<string>    body    **Definition**
    Vulnerability ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --vul_type
    optional    string    body    **Definition**
    Type
    **Constraints**
    N/A
    **Range**
    -linux_vul: Linux vulnerability
    - **app_vul**: application vulnerability
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchExportBaselineTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchExportBaselineTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "build_command_risk_level": "string",
    "build_command_risk_name": "string",
    "build_command_rule_id_list": [
      {}
    ],
    "cicd_name": "string",
    "end_latest_scan_time": 0,
    "end_latest_update_time": 0,
    "has_container": true,
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_id": "string",
    "image_id_list": [
      {}
    ],
    "image_name": "string",
    "image_size": 0,
    "image_type": "string",
    "image_version": "string",
    "instance_id": "string",
    "instance_name": "string",
    "latest_version": true,
    "namespace": "string",
    "operate_all": true,
    "risky": true,
    "scan_status": "string",
    "severity_level": "string",
    "start_latest_scan_time": 0,
    "start_latest_update_time": 0,
    "vul_id_list": [
      {}
    ],
    "vul_type": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS BatchExportBaselineTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  record_total_num
    integer    **Definition**
    Total number of exported records.
    **Range**
    The value range is 0 to 2,147,483,647.
  task_id
    string    **Definition**
    Export task ID
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "record_total_num": 1,
  "task_id": "asdwwqdtut01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
