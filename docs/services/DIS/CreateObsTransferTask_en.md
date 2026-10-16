# CreateObsTransferTask

This API is used to add OBS dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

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
  --obs_destination_descriptor.agency_name
    optional    string    body    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  --obs_destination_descriptor.consumer_strategy
    optional    string    body    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  --obs_destination_descriptor.deliver_time_interval
    optional    integer    body    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  --obs_destination_descriptor.destination_file_type
    optional    string    body    Dump file format.
    
    - **text**: This is the default value.
    - **parquet**
    - **carbon**
    
    Note:
    
    The **parquet** or **carbon** format can be selected only when **Source Data Type** is set to **JSON** and **Dump Destination** is set to **OBS**.
  --obs_destination_descriptor.file_prefix
    optional    string    body    Directory to store files that will be dumped to OBS. Different directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  --obs_destination_descriptor.obs_bucket_path
    optional    string    body    Name of the OBS bucket used to store the stream data
  --obs_destination_descriptor.partition_format
    optional    string    body    Directory structure of the object file written into OBS. The directory structure is in the format of yyyy/MM/dd/HH/mm (time at which the dump task was created).- **N/A**: If this parameter is left blank, the time directory format will not be used.- **yyyy**: year.- **yyyy/MM**: year and month.- **yyyy/MM/dd**: year, month, and day.- **yyyy/MM/dd/HH**: year, month, day, and hour.- **yyyy/MM/dd/HH/mm**: year, month, day, hour, and minute.For example, if the dump task was created at 14:49 on November 10, 2017, then the directory structure is **2017 > 11 > 10 > 14 > 49**.Default value: emptyNote:After the data is dumped successfully, the storage directory structure is **obs_bucket_path/file_prefix/partition_format**.
  --obs_destination_descriptor.processing_schema.timestamp_format
    optional    string    body    OBS directory generated based on the timestamp format. This parameter is mandatory when the timestamp type of the source data is **String**.
  --obs_destination_descriptor.processing_schema.timestamp_name
    optional    string    body    Attribute name of the source data timestamp
  --obs_destination_descriptor.processing_schema.timestamp_type
    optional    string    body    Type of the source data timestamp.
    
    - String
    - **Timestamp**: 13-bit timestamp of the long type
  --obs_destination_descriptor.record_delimiter
    optional    string    body    Delimiter for the dump file, which is used to separate the user data that is written into the dump file.
    
    Options:
    
    - **Comma (,)**: default value
    - **Semicolon (;)**
    - **Vertical bar (|)**
    - **Newline (\n)**
  --obs_destination_descriptor.task_name
    optional    string    body    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
```

## Examples

1. Run `hcloud DIS CreateObsTransferTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateObsTransferTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "destination_type": "value",
    "obs_destination_descriptor": {
      "agency_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "destination_file_type": "value",
      "file_prefix": "value",
      "obs_bucket_path": "value",
      "partition_format": "value",
      "processing_schema": {
        "timestamp_format": "value",
        "timestamp_name": "value",
        "timestamp_type": "value"
      },
      "record_delimiter": "value",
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
hcloud DIS CreateObsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
