# CreateMrsTransferTask

This API is used to add MRS dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 02 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream
  --destination_type
    required    string    body    Type of the dump task.
    
    - **OBS**: Data is dumped to OBS.
    - **MRS**: Data is dumped to MRS.
    - **DLI**: Data is dumped to DLI.
    - **CLOUDTABLE**: Data is dumped to CloudTable.
    - **DWS**: Data is dumped to DWS.
  --mrs_destination_descriptor.agency_name
    optional    string    body    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  --mrs_destination_descriptor.consumer_strategy
    optional    string    body    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  --mrs_destination_descriptor.deliver_time_interval
    optional    integer    body    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  --mrs_destination_descriptor.file_prefix
    optional    string    body    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  --mrs_destination_descriptor.hdfs_prefix_folder
    optional    string    body    Directory to store files that will be dumped to the chosen MRS cluster. Different directory levels are separated by slash (/).
    
    The directory name contains 0 to 50 characters.
    
    This parameter is left blank by default.
  --mrs_destination_descriptor.mrs_cluster_id
    optional    string    body    ID of the MRS cluster to which data in the DIS stream will be dumped
  --mrs_destination_descriptor.mrs_cluster_name
    optional    string    body    Name of the MRS cluster to which data in the DIS stream will be dumped.
    
    Note:
    
    Only MRS clusters with non-Kerberos authentication are supported.
  --mrs_destination_descriptor.mrs_hdfs_path
    optional    string    body    Hadoop Distributed File System (HDFS) path of the MRS cluster to which data in the DIS stream will be dumped
  --mrs_destination_descriptor.obs_bucket_path
    optional    string    body    Name of the OBS bucket used to temporarily store data in the DIS stream
  --mrs_destination_descriptor.retry_duration
    optional    string    body    Time duration for DIS to retry if data fails to be dumped. If the retry time exceeds the value of this parameter, the data that fails to be dumped is backed up to the **OBS bucket/
    file_prefix/mrs_error** directory.
    
    Value range: 0–7200
    
    Unit: second
    
    Default value: **1800**
    
    If the value is set to **0**, no retry is allowed.
  --mrs_destination_descriptor.task_name
    optional    string    body    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
```

## Examples

1. Run `hcloud DIS CreateMrsTransferTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateMrsTransferTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "destination_type": "value",
    "mrs_destination_descriptor": {
      "agency_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "file_prefix": "value",
      "hdfs_prefix_folder": "value",
      "mrs_cluster_id": "value",
      "mrs_cluster_name": "value",
      "mrs_hdfs_path": "value",
      "obs_bucket_path": "value",
      "retry_duration": "value",
      "task_name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreateMrsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
