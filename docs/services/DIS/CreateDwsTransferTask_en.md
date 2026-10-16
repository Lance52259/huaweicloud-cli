# CreateDwsTransferTask

This API is used to add DWS dump tasks.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/streams/{{stream_name}}/transfer-tasks`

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
  --dws_destination_descriptor.agency_name
    optional    string    body    Name of the agency created on IAM. DIS uses an agency to access your specified resources. Agency parameter settings:- **Agency Type**: **Cloud service**- **Cloud Service**: **DIS**- **Validity Period**: **Unlimited**- Set **Policy** to **Tenant Administrator** on the OBS project in the **Global service** region.If agencies are available, you can use an IAM API to obtain the available agencies.This parameter cannot be left unspecified and the parameter value cannot exceed 64 characters.If there are dump tasks on the console, the system displays a message indicating that an agency will be automatically created. The name of the automatically created agency is **dis_admin_agency**.
  --dws_destination_descriptor.consumer_strategy
    optional    string    body    Offset.
    
    - **LATEST**: maximum offset, indicating that the latest data will be extracted.
    - **TRIM_HORIZON**: minimum offset, indicating that the earliest data will be extracted.
  --dws_destination_descriptor.deliver_time_interval
    optional    integer    body    User-defined interval at which data is imported from the current DIS stream into OBS. If no data is pushed to the DIS stream during the current interval, no dump file package will be generated.
    
    Unit: second
  --dws_destination_descriptor.dws_cluster_id
    optional    string    body    ID of the DWS cluster to which will be dumped
  --dws_destination_descriptor.dws_cluster_name
    optional    string    body    Name of the DWS cluster that stores the data in the stream
  --dws_destination_descriptor.dws_database_name
    optional    string    body    Name of the DWS database that stores the data in the stream
  --dws_destination_descriptor.dws_delimiter
    optional    string    body    Delimiter used to separate the columns in the DWS tables into which user data is inserted.
    
    The delimiter can be a comma (,), semicolon (;), or vertical bar (|).
  --dws_destination_descriptor.dws_schema
    optional    string    body    Schema of the DWS database to which data will be dumped
  --dws_destination_descriptor.dws_table_columns
    optional    string    body    Column to be dumped to the DWS table. If the value is null or empty, all columns are dumped by default. For example, c1,c2 indicates that columns c1 and c2 in the schema are dumped to DWS.
    
    This parameter is left blank by default.
  --dws_destination_descriptor.dws_table_name
    optional    string    body    Name of the DWS table that stores the data in the stream
  --dws_destination_descriptor.file_prefix
    optional    string    body    Self-defined directory created in the OBS bucket and used to temporarily store data in the DIS stream. Directory levels are separated by slashes (/) and cannot start with slashes.
    
    The value can contain a maximum of 50 characters, including letters, digits, underscores (_), and slashes (/).
    
    This parameter is left blank by default.
  --dws_destination_descriptor.kms_user_key_id
    optional    string    body    ID of the key created in KMS and used to encrypt the password of the DWS database
  --dws_destination_descriptor.kms_user_key_name
    optional    string    body    Name of the key created in KMS and used to encrypt the password of the DWS database
  --dws_destination_descriptor.obs_bucket_path
    optional    string    body    Name of the OBS bucket used to temporarily store data in the DIS stream
  --dws_destination_descriptor.options.compatible_illegal_chars
    optional    string    body    Specifies whether to tolerate invalid characters during data import. Specifies whether to convert invalid characters based on the conversion rule and import them to the database, or to report an error and stop the import.
    
    Options:
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  --dws_destination_descriptor.options.error_table_name
    optional    string    body    Name of the error table that records data format errors. After the parallel import is complete, you can query the error information table to obtain the detailed error information.
  --dws_destination_descriptor.options.fill_missing_fields
    optional    string    body    Whether to set the field to **Null** or enable an error message to be displayed in the error table when the last field in a row of the data source file is missing during database import
    
    Options:
    
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  --dws_destination_descriptor.options.ignore_extra_data
    optional    string    body    Whether to ignore the extra columns when the number of fields in the data source file is greater than the number of columns defined in the external table. This parameter is used only during data import.
    
    Options:
    
    - true/on
    - false/off
    
    Default value: **false** or **off**
  --dws_destination_descriptor.options.reject_limit
    optional    string    body    Maximum number of data format errors allowed during the data import. If the number of data format errors does not reach the maximum, the data import is successful.
    
    Options:
    
    - Integer value
    - **unlimited**
    
    Default value: 0, indicating that an error message is returned immediately a data format error occurs.
  --dws_destination_descriptor.retry_duration
    optional    string    body    Duration when you can constantly retry dumping data to DWS after the dump fails. If the duration expires but the dump still fails, the data will be backed up to the **OBS bucket name/file_prefix/dws_error** directory.Value range: 0–7200Unit: secondDefault value: **1800**
  --dws_destination_descriptor.task_name
    optional    string    body    Name of the dump task. The task name consists of letters, digits, hyphens (-), and underscores (_). It contains 1 to 64 characters.
  --dws_destination_descriptor.user_name
    optional    string    body    Username of the DWS database to which data will be dumped
  --dws_destination_descriptor.user_password
    optional    string    body    Password of the DWS database to which data will be dumped
```

## Examples

1. Run `hcloud DIS CreateDwsTransferTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS CreateDwsTransferTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "destination_type": "value",
    "dws_destination_descriptor": {
      "agency_name": "value",
      "consumer_strategy": "value",
      "deliver_time_interval": 1,
      "dws_cluster_id": "value",
      "dws_cluster_name": "value",
      "dws_database_name": "value",
      "dws_delimiter": "value",
      "dws_schema": "value",
      "dws_table_columns": "value",
      "dws_table_name": "value",
      "file_prefix": "value",
      "kms_user_key_id": "value",
      "kms_user_key_name": "value",
      "obs_bucket_path": "value",
      "options": {
        "compatible_illegal_chars": "value",
        "error_table_name": "value",
        "fill_missing_fields": "value",
        "ignore_extra_data": "value",
        "reject_limit": "value"
      },
      "retry_duration": "value",
      "task_name": "value",
      "user_name": "value",
      "user_password": "value"
    }
  },
  "path": {
    "project_id": "value",
    "stream_name": "value"
  }
}
```

```bash
hcloud DIS CreateDwsTransferTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
