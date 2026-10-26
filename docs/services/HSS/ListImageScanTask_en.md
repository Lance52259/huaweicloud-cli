# ListImageScanTask

This API is used to obtain the scan task list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**
    General task type.
    **Constraints**
    N/A
    **Range**
    - **image_sync**: image synchronization
    - **image_scan**: image scan
    **Default Value**
    N/A
  --create_time
    optional    integer    query    **Definition**
    Task creation time, in milliseconds.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 4070880000000
    
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    Task end time, in milliseconds.
    **Constraints**
    N/A
    **Range**
    Minimum value: 0; maximum value: 4070880000000
    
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
  --global_image_type
    optional    string    query    **Definition**
    Image type.
    **Constraints**
    N/A
    **Range**
    
    - **local**: local image
    - **registry**: repository image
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
  --scan_scope
    optional    integer    query    **Definition**
    Risk type
    **Constraints**
    N/A
    **Range**
    
    - **0**: none.
    - **0x7fffffff**: all.
    - **0x000f0000**: vulnerability.
    - **0x0000f000**: baseline check.
    - **0x00000f00**: malicious file.
    - **0x000000f0**: sensitive information.
    - **0x0000000f**: software compliance.
    **Default Value**
    N/A
  --task_id
    optional    string    query    **Definition**
    Job ID.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --task_name
    optional    string    query    **Definition**
    Task name fuzzy match.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 256 characters
    
    **Default Value**
    N/A
  --task_status
    optional    string    query    **Definition**
    Tasks
    **Constraints**
    N/A
    **Range**
    - **scanning**: scanning
    - **finished**: completed
    **Default Value**
    N/A
  --task_type
    optional    string    query    **Definition**
    Specific task type.
    **Constraints**
    N/A
    **Range**
    - **cycle**: scheduled scan
    - **manual**: manual scan
    - **autoSync**: scheduled synchronization
    - **manualSync**: manual synchronization
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListImageScanTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListImageScanTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "global_image_type": "value",
    "limit": 1,
    "offset": 1,
    "scan_scope": 1,
    "task_id": "value",
    "task_name": "value",
    "task_status": "value",
    "task_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListImageScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].task_id
    string    **Definition**
    Task ID
    **Range**
    Length: 1 to 256 characters
  data_list.[N].policy_id
    string    **Definition**
    Policy ID.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].task_name
    string    **Definition**
    Task Name
    **Range**
    Length: 1 to 256 characters
  data_list.[N].begin_time
    integer    **Definition**
    Started
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].end_time
    integer    **Definition**
    Ended
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].remain_min
    integer    **Definition**
    Remaining time of a task.
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].task_type
    string    **Definition**
    Specific task type.
    **Range**
    - **cycle**: scheduled scan.
    - **manual**: manual scan.
    - **autoSync**: scheduled synchronization.
    - **manualSync**: manual synchronization.
  data_list.[N].image_type
    string    **Definition**
    Image type.
    **Range**
    - **local**: local image.
    - **registry**: repository image.
  data_list.[N].task_status
    integer    **Definition**
    Scan progress status.
    **Range**
    - **100**: The scan is complete.
    - **0-100**: scan progress.
    - **-1**: The scan is terminated.
    - **-2**: The scan times out.
    - **-3**: The scan is abnormal.
  data_list.[N].scan_scope
    integer    **Definition**
    Risk type
    **Range**
    - **0**: none.
    - **0x7fffffff**: all.
    - **0x000f0000**: vulnerability.
    - **0x0000f000**: baseline check.
    - **0x00000f00**: malicious file.
    - **0x000000f0**: sensitive information.
    - **0x0000000f**: software compliance.
  data_list.[N].rate_limit
    integer    **Definition**
    Scan speed limit (unit: images/hour)
    **Range**
    Minimum value: 0; maximum value: 1000
  data_list.[N].is_all
    boolean    **Definition**
    Scan all images.
    **Range**
    - **true**: All images are scanned.
    - **false**: Scan specified images.
  data_list.[N].failed_num
    integer    **Definition**
    Number of images that fail to be scanned
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].success_num
    integer    **Definition**
    Number of images that are successfully scanned
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].total_num
    integer    **Definition**
    Total number of images associated with a task.
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].risky_num
    integer    **Definition**
    Total number of images with vulnerability risks, baseline risks, and malicious files
    **Range**
    Minimum value: 0; maximum value: 2147483547
  data_list.[N].sync_task_type
    string    **Definition**
    Synchronization task type.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].failed_reason
    string    **Definition**
    reason
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].id
    integer    **Definition**
    ID of the failed image.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].failed_images.[N].registry_id
    string    **Definition**
    Image repository ID.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].registry_name
    string    **Definition**
    Image repository name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].namespace
    string    **Definition**
    Namespace
    **Range**
    Length: 0 to 128 characters
  data_list.[N].failed_images.[N].registry_type
    string    **Definition**
    Image repository type.
    **Range**
    - **SwrPrivate**: SWR private repository
    - **SwrShared**: SWR shared repository
    - **SwrEnterprise**: SWR enterprise repository
    - **Harbor**: Harbor repository
    - **Jfrog**: JFrog repository
    - **Other**: other repository
  data_list.[N].failed_images.[N].failed_reason
    string    **Definition**
    reason
    **Range**
    Length: 0 to 128 characters
  total_num
    integer    **Definition**
    Total tasks
    **Range**
    Minimum value: 0; maximum value: 1000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "begin_time": 1755536448006,
      "end_time": 1755536451911,
      "failed_images": [],
      "failed_num": 0,
      "success_num": 3,
      "task_id": "d5ceaaf4-0124-4f15-b039-b8fc4b07e340",
      "task_name": "AutomaticImageAssetSynchronization_1755536448006",
      "task_status": 100,
      "task_type": "autoSync",
      "total_num": 3
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
