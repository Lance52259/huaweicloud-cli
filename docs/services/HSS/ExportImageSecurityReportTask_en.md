# ExportImageSecurityReportTask

Create a task to export all or multiple image security reports. The malicious files, software information, file information, sensitive information, software compliance, and image building instruction risks can be exported.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/security-report/export-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --export_size
    required    integer    body    Number of exported data records.
  --operate_all
    required    boolean    body    If the value is **true**, all images are queried. You can transfer other parameters to filter image data.
  --security_report_type
    required    string    body    **Definition**
    Security report type.
    **Constraints**
    N/A
    **Range**
    - **malwares**: malicious file information
    - **apps**: software information
    - **files**: file information
    - **sensitive-info**: sensitive information
    - **non-compliant-app**: software compliance information
    - **build-command-risks**: image building command risk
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
    optional    string    body    Name of a building instruction risk.
  --build_command_rule_id_list.[N]
    optional    array<string>    body    Risk detection rule ID.
  --cicd_name
    optional    string    body    CICD name
  --end_latest_scan_time
    optional    integer    body    End date of the latest scan completion time, in ms.
  --end_latest_update_time
    optional    integer    body    Creation end date, in ms.
  --has_malicious_file
    optional    boolean    body    Whether there are malicious files
  --has_unsafe_setting
    optional    boolean    body    Whether baseline check exists
  --has_vul
    optional    boolean    body    Whether there are software vulnerabilities
  --image_id
    optional    string    body    Image ID
  --image_id_list.[N]
    optional    array<string>    body    Specifies the IDs of the images to be exported. This parameter is mandatory when operate_all is set to false. Enter the image ID for a local/CICD image, and enter the ID returned by the image list for a repository image.
  --image_name
    optional    string    body    Image name
  --image_size
    optional    integer    body    Image size
  --image_type
    optional    string    body    **Definition**
    Image type. When exporting local and CI/CD image reports, you need to transfer the **image_type** parameter. If this parameter is not transferred, the image data of other repositories is exported by default.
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
  --image_version
    optional    string    body    Image version
  --instance_name
    optional    string    body    Enterprise image instance name
  --latest_version
    optional    boolean    body    Display latest image versions only
  --namespace
    optional    string    body    Organization name.
  --risky
    optional    boolean    body    Whether there are security risks, including:
      - true: There is a risk.
      - false: no risk
  --scan_status
    optional    string    body    Scan status. Its value can be:
      - unscan
      - success
      - scanning
      - failed
      - download_failed
      - image_oversized
  --severity_level
    optional    string    body    Image risk level, which is displayed after the image scanning is complete. The options are as follows:
      - Security: security
      - Low: low risk
      - Medium: medium risk
      - High: high risk
  --start_latest_scan_time
    optional    integer    body    Start date of latest scan completion time, in ms.
  --start_latest_update_time
    optional    integer    body    Creation start date, in ms.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ExportImageSecurityReportTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ExportImageSecurityReportTask --skeleton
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
    "export_size": 0,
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
    "instance_name": "string",
    "latest_version": true,
    "namespace": "string",
    "operate_all": true,
    "risky": true,
    "scan_status": "string",
    "security_report_type": "string",
    "severity_level": "string",
    "start_latest_scan_time": 0,
    "start_latest_update_time": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ExportImageSecurityReportTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "asdwwqdtut01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
