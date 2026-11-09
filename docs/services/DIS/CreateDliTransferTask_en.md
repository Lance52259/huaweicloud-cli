# CreateDliTransferTask

This API is used to add DLI dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 03 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --dli_destination_descriptor.agency_name
    optional    string    body    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  --dli_destination_descriptor.consumer_strategy
    optional    string    body    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  --dli_destination_descriptor.deliver_time_interval
    optional    integer    body    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  --dli_destination_descriptor.dli_database_name
    optional    string    body    Name of the DLI database to which data in the DIS stream will be dumped
  --dli_destination_descriptor.dli_table_name
    optional    string    body    Name of the DLI table to which data in the DIS stream will be dumped.
    
    Note:
    
    Only tables whose data location is DLI are supported, and you must have the permission to insert data into the tables.
  --dli_destination_descriptor.file_prefix
    optional    string    body    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  --dli_destination_descriptor.obs_bucket_path
    optional    string    body    Name of the OBS bucket used to temporarily store data in the DIS stream
  --dli_destination_descriptor.retry_duration
    optional    string    body    Time duration for DIS to retry if data fails to be dumped to DLI. If the retry time exceeds the value of this parameter, the data that fails to be dumped is backed up to the **OBS bucket/file_prefix/dli_error** directory.Value range: 0–7200Unit: secondDefault value: **1800**If the value is set to **0**, no retry is allowed.
  --dli_destination_descriptor.task_name
    optional    string    body    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS CreateDliTransferTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateDliTransferTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "destination_type": "OBS",
    "dli_destination_descriptor": {
      "agency_name": "string",
      "consumer_strategy": "LATEST",
      "deliver_time_interval": 0,
      "dli_database_name": "string",
      "dli_table_name": "string",
      "file_prefix": "string",
      "obs_bucket_path": "string",
      "retry_duration": "string",
      "task_name": "string"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DIS CreateDliTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
