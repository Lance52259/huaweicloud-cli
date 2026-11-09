# CreateCloudTableTransferTask

This API is used to add CloudTable dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 04 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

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
  --cloudtable_destination_descriptor.agency_name
    optional    string    body    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  --cloudtable_destination_descriptor.backup_file_prefix
    optional    string    body    Self-defined directory created in the OBS bucket and used to back up data that failed to be dumped to CloudTable. Directory levels are separated by slashes (/) and cannot start with slashes.Value range: a string of letters, digits, and underscores (_)Maximum length: 50 charactersThis parameter is left blank by default.
  --cloudtable_destination_descriptor.cloudtable_cluster_id
    optional    string    body    ID of the CloudTable cluster to which data will be dumped.
    
    If you choose to dump data to OpenTSDB, OpenTSDB must be enabled for the cluster.
  --cloudtable_destination_descriptor.cloudtable_cluster_name
    optional    string    body    Name of the CloudTable cluster to which data will be dumped.
    
    If you choose to dump data to OpenTSDB, OpenTSDB must be enabled for the cluster.
  --cloudtable_destination_descriptor.cloudtable_row_key_delimiter
    optional    string    body    Delimiter used to separate the user data that generates HBase row keys. Value range: ,. |;\-_~Default value: .
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].column_family_name
    optional    string    body    Name of the HBase column family to which data will be dumped
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].column_name
    optional    string    body    Name of the HBase column to which data will be dumped.
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].type
    optional    string    body    JSON attribute type of JSON data in the DIS stream
  --cloudtable_destination_descriptor.cloudtable_schema.columns.[N].value
    optional    string    body    JSON attribute name, which is used to generate HBase column values for JSON data in the DIS stream.
  --cloudtable_destination_descriptor.cloudtable_schema.row_key.[N].type
    optional    string    body    JSON attribute type of JSON data in the DIS stream
  --cloudtable_destination_descriptor.cloudtable_schema.row_key.[N].value
    optional    string    body    JSON attribute name, which is used to generate HBase rowkeys for JSON data in the DIS stream.
  --cloudtable_destination_descriptor.cloudtable_table_name
    optional    string    body    HBase table name of the CloudTable cluster to which data will be dumped. The parameter is mandatory when data is dumped to the CloudTable HBase.
  --cloudtable_destination_descriptor.consumer_strategy
    optional    string    body    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  --cloudtable_destination_descriptor.deliver_time_interval
    optional    integer    body    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  --cloudtable_destination_descriptor.obs_backup_bucket_path
    optional    string    body    Name of the OBS bucket used to back up data that failed to be dumped to CloudTable
  --cloudtable_destination_descriptor.opentsdb_schema.[N].metric.[N].type
    optional    string    body    - **Constant**: The value of **metric** is the value of **Value**.
    - **String**: The value of **metric** is the value of the JSON attribute of the user data in the stream.
  --cloudtable_destination_descriptor.opentsdb_schema.[N].metric.[N].value
    optional    string    body    Constant or JSON attribute name of the user data in the stream
    
    The value contains 1 to 32 characters. Only letters, digits, and periods (.) are allowed.
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].name
    optional    string    body    Tag name of the OpenTSDB data that stores the data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].type
    optional    string    body    Type name of the JSON attribute of the user data in the stream
    
    Options:
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  --cloudtable_destination_descriptor.opentsdb_schema.[N].tags.[N].value
    optional    string    body    Constant or JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.format
    optional    string    body    This parameter is mandatory when **type** is set to **String**. When the value type of the JSON attribute of the user data in the stream is **Date**, **format** is required to convert the data format to generate the timestamp of OpenTSDB.Options:- yyyy/MM/dd HH:mm:ss- MM/dd/yyyy HH:mm:ss- dd/MM/yyyy HH:mm:ss- yyyy-MM-dd HH:mm:ss- MM-dd-yyyy HH:mm:ss- dd-MM-yyyy HH:mm:ss
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.type
    optional    string    body    - **Timestamp**: The value type of the JSON attribute of the user data in the stream is **Timestamp**, and the timestamp of OpenTSDB can be generated without converting the data format.- **String**: The value type of the JSON attribute of the user data in the stream is **Date**, and the timestamp of OpenTSDB can be generated only after the data format is converted.
  --cloudtable_destination_descriptor.opentsdb_schema.[N].timestamp.value
    optional    string    body    JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  --cloudtable_destination_descriptor.opentsdb_schema.[N].value.type
    optional    string    body    Type name of the JSON attribute of the user data in the stream
    
    Options:
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  --cloudtable_destination_descriptor.opentsdb_schema.[N].value.value
    optional    string    body    Constant or JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  --cloudtable_destination_descriptor.retry_duration
    optional    string    body    Time duration for DIS to retry if data fails to be dumped to CloudTable. If the duration is exceeded but the dump still fails, the data will be backed up to *OBS bucket name*/*backup_file_prefix*/**cloudtable_error** or *OBS bucket name*/*backup_file_prefix*/**opentsdb_error**.Value range: 0–7200Unit: secondDefault value: **1800**
  --cloudtable_destination_descriptor.task_name
    optional    string    body    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DIS CreateCloudTableTransferTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateCloudTableTransferTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloudtable_destination_descriptor": {
      "agency_name": "string",
      "backup_file_prefix": "string",
      "cloudtable_cluster_id": "string",
      "cloudtable_cluster_name": "string",
      "cloudtable_row_key_delimiter": "string",
      "cloudtable_schema": {
        "columns": [
          {
            "column_family_name": "string",
            "column_name": "string",
            "type": "Bigint",
            "value": "string"
          }
        ],
        "row_key": [
          {
            "type": "Bigint",
            "value": "string"
          }
        ]
      },
      "cloudtable_table_name": "string",
      "consumer_strategy": "LATEST",
      "deliver_time_interval": 0,
      "obs_backup_bucket_path": "string",
      "opentsdb_schema": [
        {
          "metric": [
            {
              "type": "Constant",
              "value": "string"
            }
          ],
          "tags": [
            {
              "name": "string",
              "type": "string",
              "value": "string"
            }
          ],
          "timestamp": {
            "format": "yyyy/MM/dd HH:mm:ss",
            "type": "string",
            "value": "string"
          },
          "value": {
            "type": "string",
            "value": "string"
          }
        }
      ],
      "retry_duration": "string",
      "task_name": "string"
    },
    "destination_type": "OBS"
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
hcloud DIS CreateCloudTableTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
