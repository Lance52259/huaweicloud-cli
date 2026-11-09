# BatchExportLocalVulTask

This API is used to batch export vulnerabilities from local images. (Full export is supported.)

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/image/local-vulnerability/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    Region ID
  --export_size
    required    integer    query    Number of exported data records.
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --end_latest_scan_time
    optional    integer    body    End date of the latest scan completion time, in ms.
  --end_latest_update_time
    optional    integer    body    Creation end date, in ms.
  --handle_status
    optional    string    body    Vulnerability handling status. The options are as follows:
      - unhandled
      - handled
  --has_container
    optional    boolean    body    **Definition**
    Whether there are containers.
    **Constraints**
    N/A
    **Range**
    - **true**
    - **false**
    
    **Default Value**
    N/A
  --image_id_list.[N]
    optional    array<string>    body    Specifies the list of images to be exported. If operate_all is set to false, you need to enter the batch query criteria. image_id specifies the image ID, which is the unique image ID. For private images and shared images, the value is the image ID returned in the image list.
  --image_name
    optional    string    body    Image name
  --image_size
    optional    integer    body    Image size
  --image_version
    optional    string    body    Image version
  --operate_all
    optional    boolean    body    If the value is true, you can query all data based on the filter criteria.
  --scan_status
    optional    string    body    **Definition**
    Scan status
    **Constraints**
    N/A
    **Range**
      - unscan
      - success
      - scanning
      - failed
      - download_failed
      - image_oversized
      - waiting_for_scan
    - image_scan_stop: The scan is stopped.
    **Default Value**
    N/A
  --start_latest_scan_time
    optional    integer    body    The start time of latest scan completion, in ms.
  --start_latest_update_time
    optional    integer    body    Creation start date, in ms.
  --vul_id_list.[N]
    optional    array<string>    body    Vulnerability ID list for the image vulnerability export.
  --vul_type
    optional    string    body    Vulnerability type. The options are as follows:
      -linux_vul: Linux vulnerability
      -app_vul: application vulnerability
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS BatchExportLocalVulTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS BatchExportLocalVulTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_latest_scan_time": 0,
    "end_latest_update_time": 0,
    "handle_status": "unhandled",
    "has_container": true,
    "image_id_list": [
      {}
    ],
    "image_name": "string",
    "image_size": 0,
    "image_version": "string",
    "operate_all": true,
    "scan_status": "success",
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
hcloud HSS BatchExportLocalVulTask --cli-profile=profileName --cli-jsonInput=request.json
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
