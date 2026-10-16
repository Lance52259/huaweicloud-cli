# ShowTransferTask

This API is used to query details of a dump task.

- Service: DIS (DIS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks/{{task_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_name
    required    string    path    Name of the stream
  --task_name
    required    string    path    Name of the dump task to be queried
```

## Examples

```bash
hcloud DIS ShowTransferTask --cli-profile=profileName --project_id=value --stream_name=value --task_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  stream_name
    string    Name of the stream to which the dump task belongs
  task_name
    string    Name of the dump task
  state
    string    Dump task status.
    
    - **ERROR**: An error occurs.
    - **STARTING**: The task is starting.
    - **PAUSED**: The task has been stopped.
    - **RUNNING**: The task is running.
    - **DELETE**: The task has been deleted.
    - **ABNORMAL**: The task is abnormal.
  destination_type
    string    Type of the dump task.
    
    - **OBS**: Data is dumped to OBS.
    - **MRS**: Data is dumped to MRS.
    - **DLI**: Data is dumped to DLI.
    - **CLOUDTABLE**: Data is dumped to CloudTable.
    - **DWS**: Data is dumped to DWS.
  create_time
    integer    Time when the dump task is created
  last_transfer_timestamp
    integer    Latest dump time of the dump task
  partitions.[N].status
    string    Current status of the partition
    
    - **CREATING**
    - **ACTIVE**
    - **DELETED**
    - **EXPIRED**
  partitions.[N].partition_id
    string    Unique identifier of the partition
  partitions.[N].hash_range
    string    Possible value range of the hash key used by the partition
  partitions.[N].sequence_number_range
    string    Sequence number range of the partition
  partitions.[N].parent_partitions
    string    Parent partition
  obs_destination_description.task_name
    string    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  obs_destination_description.agency_name
    string    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  obs_destination_description.deliver_time_interval
    integer    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  obs_destination_description.consumer_strategy
    string    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  obs_destination_description.file_prefix
    string    Directory to store files that will be dumped to OBS. Different directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  obs_destination_description.partition_format
    string    Directory structure of the object file written into OBS. The directory structure is in the format of yyyy/MM/dd/HH/mm (time at which the dump task was created).- **N/A**: If this parameter is left blank, the time directory format will not be used.- **yyyy**: year.- **yyyy/MM**: year and month.- **yyyy/MM/dd**: year, month, and day.- **yyyy/MM/dd/HH**: year, month, day, and hour.- **yyyy/MM/dd/HH/mm**: year, month, day, hour, and minute.For example, if the dump task was created at 14:49 on November 10, 2017, then the directory structure is **2017 > 11 > 10 > 14 > 49**.Default value: emptyNote:After the data is dumped successfully, the storage directory structure is **obs_bucket_path/file_prefix/partition_format**.
  obs_destination_description.obs_bucket_path
    string    Name of the OBS bucket used to store the stream data
  obs_destination_description.destination_file_type
    string    Dump file format.
    
    - **text**: This is the default value.
    - **parquet**
    - **carbon**
    
    Note:
    
    The **parquet** or **carbon** format can be selected only when **Source Data Type** is set to **JSON** and **Dump Destination** is set to **OBS**.
  obs_destination_description.processing_schema.timestamp_name
    string    Attribute name of the source data timestamp
  obs_destination_description.processing_schema.timestamp_type
    string    Type of the source data timestamp.
    
    - String
    - **Timestamp**: 13-bit timestamp of the long type
  obs_destination_description.processing_schema.timestamp_format
    string    OBS directory generated based on the timestamp format. This parameter is mandatory when the timestamp type of the source data is **String**.
  obs_destination_description.record_delimiter
    string    Delimiter for the dump file, which is used to separate the user data that is written into the dump file.
    
    Options:
    
    - **Comma (,)**: default value
    - **Semicolon (;)**
    - **Vertical bar (|)**
    - **Newline (\n)**
  dws_destination_descripton.task_name
    string    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  dws_destination_descripton.agency_name
    string    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  dws_destination_descripton.deliver_time_interval
    integer    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  dws_destination_descripton.consumer_strategy
    string    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  dws_destination_descripton.dws_cluster_name
    string    Name of the DWS cluster that stores the data in the stream
  dws_destination_descripton.dws_cluster_id
    string    ID of the DWS cluster to which will be dumped
  dws_destination_descripton.dws_database_name
    string    Name of the DWS database that stores the data in the stream
  dws_destination_descripton.dws_schema
    string    Schema of the DWS database to which data will be dumped
  dws_destination_descripton.dws_table_name
    string    Name of the DWS table that stores the data in the stream
  dws_destination_descripton.dws_delimiter
    string    Delimiter used to separate the columns in the DWS tables into which user data is inserted.
    
    The delimiter can be a comma (,), semicolon (;), or vertical bar (|).
  dws_destination_descripton.user_name
    string    Username of the DWS database to which data will be dumped
  dws_destination_descripton.user_password
    string    Password of the DWS database to which data will be dumped
  dws_destination_descripton.kms_user_key_name
    string    Name of the key created in KMS and used to encrypt the password of the DWS database
  dws_destination_descripton.kms_user_key_id
    string    ID of the key created in KMS and used to encrypt the password of the DWS database
  dws_destination_descripton.obs_bucket_path
    string    Name of the OBS bucket used to temporarily store data in the DIS stream
  dws_destination_descripton.file_prefix
    string    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  dws_destination_descripton.retry_duration
    string    Duration when you can constantly retry dumping data to DWS after the dump fails. If the duration expires but the dump still fails, the data will be backed up to the **OBS bucket name/file_prefix/dws_error** directory.Value range: 0–7200Unit: secondDefault value: **1800**
  dws_destination_descripton.dws_table_columns
    string    Column to be dumped to the DWS table. If the value is null or empty, all columns are dumped by default. For example, c1,c2 indicates that columns c1 and c2 in the schema are dumped to DWS.
    
    This parameter is left blank by default.
  dws_destination_descripton.options.fill_missing_fields
    string    Whether to set the field to **Null** or enable an error message to be displayed in the error table when the last field in a row of the data source file is missing during database import
    
    Options:
    
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  dws_destination_descripton.options.ignore_extra_data
    string    Whether to ignore the extra columns when the number of fields in the data source file is greater than the number of columns defined in the external table. This parameter is used only during data import.
    
    Options:
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  dws_destination_descripton.options.compatible_illegal_chars
    string    Specifies whether to tolerate invalid characters during data import. Specifies whether to convert invalid characters based on the conversion rule and import them to the database, or to report an error and stop the import.
    
    Options:
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  dws_destination_descripton.options.reject_limit
    string    Maximum number of data format errors allowed during the data import. If the number of data format errors does not reach the maximum, the data import is successful.
    
    Options:
    
    - Integer value
    - **unlimited**
    
    Default value: 0, indicating that an error message is returned immediately a data format error occurs.
  dws_destination_descripton.options.error_table_name
    string    Name of the error table that records data format errors. After the parallel import is complete, you can query the error information table to obtain the detailed error information.
  mrs_destination_description.task_name
    string    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  mrs_destination_description.agency_name
    string    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  mrs_destination_description.deliver_time_interval
    integer    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  mrs_destination_description.consumer_strategy
    string    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  mrs_destination_description.mrs_cluster_name
    string    Name of the MRS cluster to which data in the DIS stream will be dumped.
    
    Note:
    
    Only MRS clusters with non-Kerberos authentication are supported.
  mrs_destination_description.mrs_cluster_id
    string    ID of the MRS cluster to which data in the DIS stream will be dumped
  mrs_destination_description.mrs_hdfs_path
    string    Hadoop Distributed File System (HDFS) path of the MRS cluster to which data in the DIS stream will be dumped
  mrs_destination_description.file_prefix
    string    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  mrs_destination_description.hdfs_prefix_folder
    string    Directory to store files that will be dumped to the chosen MRS cluster. Different directory levels are separated by slash (/).
    
    The directory name contains 0 to 50 characters.
    
    This parameter is left blank by default.
  mrs_destination_description.obs_bucket_path
    string    Name of the OBS bucket used to temporarily store data in the DIS stream
  mrs_destination_description.retry_duration
    string    Time duration for DIS to retry if data fails to be dumped. If the retry time exceeds the value of this parameter, the data that fails to be dumped is backed up to the **OBS bucket/
    file_prefix/mrs_error** directory.
    
    Value range: 0–7200
    
    Unit: second
    
    Default value: **1800**
    
    If the value is set to **0**, no retry is allowed.
  dli_destination_description.task_name
    string    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  dli_destination_description.agency_name
    string    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  dli_destination_description.deliver_time_interval
    integer    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  dli_destination_description.consumer_strategy
    string    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  dli_destination_description.dli_database_name
    string    Name of the DLI database to which data in the DIS stream will be dumped
  dli_destination_description.dli_table_name
    string    Name of the DLI table to which data in the DIS stream will be dumped.
    
    Note:
    
    Only tables whose data location is DLI are supported, and you must have the permission to insert data into the tables.
  dli_destination_description.obs_bucket_path
    string    Name of the OBS bucket used to temporarily store data in the DIS stream
  dli_destination_description.file_prefix
    string    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  dli_destination_description.retry_duration
    string    Time duration for DIS to retry if data fails to be dumped to DLI. If the retry time exceeds the value of this parameter, the data that fails to be dumped is backed up to the **OBS bucket/file_prefix/dli_error** directory.Value range: 0–7200Unit: secondDefault value: **1800**If the value is set to **0**, no retry is allowed.
  cloudtable_destination_descripton.task_name
    string    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  cloudtable_destination_descripton.agency_name
    string    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  cloudtable_destination_descripton.deliver_time_interval
    integer    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  cloudtable_destination_descripton.consumer_strategy
    string    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  cloudtable_destination_descripton.cloudtable_cluster_name
    string    Name of the CloudTable cluster to which data will be dumped.
    
    If you choose to dump data to OpenTSDB, OpenTSDB must be enabled for the cluster.
  cloudtable_destination_descripton.cloudtable_cluster_id
    string    ID of the CloudTable cluster to which data will be dumped.
    
    If you choose to dump data to OpenTSDB, OpenTSDB must be enabled for the cluster.
  cloudtable_destination_descripton.cloudtable_table_name
    string    HBase table name of the CloudTable cluster to which data will be dumped. The parameter is mandatory when data is dumped to the CloudTable HBase.
  cloudtable_destination_descripton.cloudtable_schema.row_key.[N].value
    string    JSON attribute name, which is used to generate HBase rowkeys for JSON data in the DIS stream.
  cloudtable_destination_descripton.cloudtable_schema.row_key.[N].type
    string    JSON attribute type of JSON data in the DIS stream
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].column_family_name
    string    Name of the HBase column family to which data will be dumped
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].column_name
    string    Name of the HBase column to which data will be dumped.
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].value
    string    JSON attribute name, which is used to generate HBase column values for JSON data in the DIS stream.
  cloudtable_destination_descripton.cloudtable_schema.columns.[N].type
    string    JSON attribute type of JSON data in the DIS stream
  cloudtable_destination_descripton.opentsdb_schema.[N].metric.[N].type
    string    - **Constant**: The value of **metric** is the value of **Value**.
    - **String**: The value of **metric** is the value of the JSON attribute of the user data in the stream.
  cloudtable_destination_descripton.opentsdb_schema.[N].metric.[N].value
    string    Constant or JSON attribute name of the user data in the stream
    
    The value contains 1 to 32 characters. Only letters, digits, and periods (.) are allowed.
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.type
    string    - **Timestamp**: The value type of the JSON attribute of the user data in the stream is **Timestamp**, and the timestamp of OpenTSDB can be generated without converting the data format.- **String**: The value type of the JSON attribute of the user data in the stream is **Date**, and the timestamp of OpenTSDB can be generated only after the data format is converted.
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.value
    string    JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  cloudtable_destination_descripton.opentsdb_schema.[N].timestamp.format
    string    This parameter is mandatory when **type** is set to **String**. When the value type of the JSON attribute of the user data in the stream is **Date**, **format** is required to convert the data format to generate the timestamp of OpenTSDB.Options:- yyyy/MM/dd HH:mm:ss- MM/dd/yyyy HH:mm:ss- dd/MM/yyyy HH:mm:ss- yyyy-MM-dd HH:mm:ss- MM-dd-yyyy HH:mm:ss- dd-MM-yyyy HH:mm:ss
  cloudtable_destination_descripton.opentsdb_schema.[N].value.type
    string    Type name of the JSON attribute of the user data in the stream
    
    Options:
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  cloudtable_destination_descripton.opentsdb_schema.[N].value.value
    string    Constant or JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].name
    string    Tag name of the OpenTSDB data that stores the data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].type
    string    Type name of the JSON attribute of the user data in the stream
    
    Options:
    
    - Bigint
    - Double
    - Boolean
    - Timestamp
    - String
    - Decimal
  cloudtable_destination_descripton.opentsdb_schema.[N].tags.[N].value
    string    Constant or JSON attribute name of the user data in the stream
    
    Value range: 1–32. The value can contain only letters, digits, and underscores (_).
  cloudtable_destination_descripton.cloudtable_row_key_delimiter
    string    Delimiter used to separate the user data that generates HBase row keys. Value range: ,. |;\-_~Default value: .
  cloudtable_destination_descripton.obs_backup_bucket_path
    string    Name of the OBS bucket used to back up data that failed to be dumped to CloudTable
  cloudtable_destination_descripton.backup_file_prefix
    string    Self-defined directory created in the OBS bucket and used to back up data that failed to be dumped to CloudTable. Directory levels are separated by slashes (/) and cannot start with slashes.Value range: a string of letters, digits, and underscores (_)Maximum length: 50 charactersThis parameter is left blank by default.
  cloudtable_destination_descripton.retry_duration
    string    Time duration for DIS to retry if data fails to be dumped to CloudTable. If the duration is exceeded but the dump still fails, the data will be backed up to *OBS bucket name*/*backup_file_prefix*/**cloudtable_error** or *OBS bucket name*/*backup_file_prefix*/**opentsdb_error**.Value range: 0–7200Unit: secondDefault value: **1800**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1606554932552,
  "destination_type": "OBS",
  "last_transfer_timestamp": 1606984428612,
  "obs_destination_description": {
    "agency_name": "dis_admin_agency",
    "consumer_strategy": "LATEST",
    "deliver_time_interval": 60,
    "destination_file_type": "text",
    "file_prefix\"": "",
    "obs_bucket_path": "obsbucket",
    "partition_format": "yyyy/MM/dd",
    "record_delimiter": "\n\n",
    "retry_duration": 0
  },
  "partitions": [
    {
      "discard": 0,
      "last_transfer_offset": 289897,
      "last_transfer_timestamp": 1606984428612,
      "partitionId": "shardId-0000000000",
      "state": "RUNNING"
    }
  ],
  "state": "RUNNING",
  "stream_id": "RdMFID6edQdf8eDzc9e",
  "stream_name": "newstream",
  "task_id": "As805BudhcH1lDs6gbn",
  "task_name": "newtask"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
