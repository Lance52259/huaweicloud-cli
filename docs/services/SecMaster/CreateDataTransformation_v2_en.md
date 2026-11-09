# CreateDataTransformation

This API is used to create a data processing job.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --cu_quota_amount
    required    number    body    Quantity.
  --data_transformation_name
    required    string    body    Data conversion name.
  --description
    required    string    body    Data conversion description.
  --environment
    required    string    body    **Definition**
    Environment type.
    - **PROD**: production environment
    - **TEST**: test environment
    
    **Constraints**
    N/A
    **Range**
    - PROD
    - TEST
    
    **Default Value**
    N/A
  --job_mode
    required    string    body    **Definition**
    Job mode.
    - **STREAMING**: streaming processing
    - **BATCH**: batch processing
    - **SEARCH**: retrieval
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - BATCH
    - SEARCH
    
    **Default Value**
    N/A
  --output_table_ids.[N]
    required    array<string>    body    UUID
  --output_table_names.[N]
    required    array<string>    body    Table name.
  --script
    required    string    body    Job script.
  --status
    required    string    body    **Definition**
    Job status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  --belong
    optional    string    body    Ownership.
  --directory
    optional    string    body    Directory group.
  --input_table_id.[N]
    optional    array<string>    body    UUID
  --input_table_names.[N]
    optional    array<string>    body    Table name.
  --job_mode_setting.batch_frequency_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.batch_frequency_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.batch_overtime_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.batch_overtime_strategy_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.batch_overtime_strategy_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.batch_overtime_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.dss_id
    optional    integer    body    Long integer interval.
  --job_mode_setting.field_not_null_policy
    optional    string    body    **Definition**
    Policy for processing non-empty fields in job tables.
    
    **LOOSE**
    **STRICT**
    **Constraints**
    N/A
    **Value Range**
    
    LOOSE
    STRICT
    **Default Value**
    LOOSE
  --job_mode_setting.search_delay_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.search_delay_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.search_frequency_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.search_frequency_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.search_overtime_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.search_overtime_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.search_period_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.search_period_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.search_table_id
    optional    string    body    UUID
  --job_mode_setting.search_table_name
    optional    string    body    Table name.
  --job_mode_setting.streaming_checkpoint_ttl_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.streaming_checkpoint_ttl_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --job_mode_setting.streaming_startup_mode
    optional    string    body    **Definition**
    Job startup mode.
    - **UPGRADE**: startup in upgrade mode
    - **REFRESH_NEW**: startup in refresh mode
    
    **Constraints**
    N/A
    **Range**
    - UPGRADE
    - REFRESH_NEW
    
    **Default Value**
    N/A
  --job_mode_setting.streaming_state_ttl_interval
    optional    integer    body    Integer interval.
  --job_mode_setting.streaming_state_ttl_unit
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  --output_table_id
    optional    string    body    UUID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateDataTransformation/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateDataTransformation/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "belong": "SYSTEM",
    "cu_quota_amount": 1,
    "data_transformation_name": "Data Transformation",
    "description": "Data transformation description",
    "directory": "Directory group of HSS alert rules.",
    "environment": "PROD",
    "input_table_id": [
      {}
    ],
    "input_table_names": [
      {}
    ],
    "job_mode": "BATCH",
    "job_mode_setting": {
      "batch_frequency_interval": 0,
      "batch_frequency_unit": "MINUTE",
      "batch_overtime_interval": 0,
      "batch_overtime_strategy_interval": 0,
      "batch_overtime_strategy_unit": "MINUTE",
      "batch_overtime_unit": "MINUTE",
      "dss_id": 0,
      "field_not_null_policy": "LOOSE",
      "search_delay_interval": 0,
      "search_delay_unit": "MINUTE",
      "search_frequency_interval": 0,
      "search_frequency_unit": "MINUTE",
      "search_overtime_interval": 0,
      "search_overtime_unit": "MINUTE",
      "search_period_interval": 0,
      "search_period_unit": "MINUTE",
      "search_table_id": "00000000-0000-0000-0000-000000000000",
      "search_table_name": "tableName",
      "streaming_checkpoint_ttl_interval": 0,
      "streaming_checkpoint_ttl_unit": "MINUTE",
      "streaming_startup_mode": "UPGRADE",
      "streaming_state_ttl_interval": 0,
      "streaming_state_ttl_unit": "MINUTE"
    },
    "output_table_id": "00000000-0000-0000-0000-000000000000",
    "output_table_ids": [
      {}
    ],
    "output_table_names": [
      {}
    ],
    "script": "select status, count(*) as count from table group by status",
    "status": "ENABLED"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateDataTransformation/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_transformation_id
    string    UUID
  data_transformation_name
    string    Data conversion name.
  script
    string    Job script.
  status
    string    **Definition**
    Job status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  directory
    string    Directory group.
  description
    string    Data conversion description.
  job_mode
    string    **Definition**
    Job mode.
    - **STREAMING**: streaming processing
    - **BATCH**: batch processing
    - **SEARCH**: retrieval
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - BATCH
    - SEARCH
    
    **Default Value**
    N/A
  job_mode_setting.batch_overtime_interval
    integer    Integer interval.
  job_mode_setting.batch_overtime_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.batch_frequency_interval
    integer    Integer interval.
  job_mode_setting.batch_frequency_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.streaming_state_ttl_interval
    integer    Integer interval.
  job_mode_setting.streaming_state_ttl_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.streaming_checkpoint_ttl_interval
    integer    Integer interval.
  job_mode_setting.streaming_checkpoint_ttl_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.streaming_startup_mode
    string    **Definition**
    Job startup mode.
    - **UPGRADE**: startup in upgrade mode
    - **REFRESH_NEW**: startup in refresh mode
    
    **Constraints**
    N/A
    **Range**
    - UPGRADE
    - REFRESH_NEW
    
    **Default Value**
    N/A
  job_mode_setting.batch_overtime_strategy_interval
    integer    Integer interval.
  job_mode_setting.batch_overtime_strategy_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.search_delay_interval
    integer    Integer interval.
  job_mode_setting.search_delay_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.search_frequency_interval
    integer    Integer interval.
  job_mode_setting.search_frequency_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.search_overtime_interval
    integer    Integer interval.
  job_mode_setting.search_overtime_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.search_period_interval
    integer    Integer interval.
  job_mode_setting.search_period_unit
    string    **Definition**
    Time unit.
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**: month
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    - **MONTH**
    
    **Default Value**
    N/A
  job_mode_setting.search_table_id
    string    UUID
  job_mode_setting.search_table_name
    string    Table name.
  job_mode_setting.field_not_null_policy
    string    **Definition**
    Policy for processing non-empty fields in job tables.
    
    **LOOSE**
    **STRICT**
    **Constraints**
    N/A
    **Value Range**
    
    LOOSE
    STRICT
    **Default Value**
    LOOSE
  process_status
    string    **Definition**
    Job processing status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **ENABLING**: being enabled
    - **DISABLING**: being disabled
    - **DELETING**: being deleted
    - **CREATE_FAILED**: creation failed
    - **UPDATE_FAILED**: update failed
    - **ENABLE_FAILED**: enabling failed
    - **DISABLE_FAILED**: disabling failed
    - **DELETE_FAILED**: deletion failed
    - **RECOVERING**: being recovered
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - ENABLING
    - DISABLING
    - DELETING
    - CREATE_FAILED
    - UPDATE_FAILED
    - ENABLE_FAILED
    - DISABLE_FAILED
    - DELETE_FAILED
    - RECOVERING
    
    **Default Value**
    N/A
  process_error
    string    **Definition**
    Data processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  environment
    string    **Definition**
    Environment type.
    - **PROD**: production environment
    - **TEST**: test environment
    
    **Constraints**
    N/A
    **Range**
    - PROD
    - TEST
    
    **Default Value**
    N/A
  output_table_id
    string    UUID
  output_table_name
    string    Table name.
  output_table_ids.[N]
    array<string>    UUID
  output_table_names.[N]
    array<string>    Table name.
  create_by
    string    Creator.
  create_time
    integer    Timestamp, in ms.
  update_by
    string    Updater.
  update_time
    integer    Timestamp, in ms.
  delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_by": "test_user",
  "create_time": 1768535283921,
  "data_transformation_id": "0b1a2c82-499a-4f4d-bb3e-d48b30c9f432",
  "data_transformation_name": "test_data",
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "environment": "PROD",
  "job_mode": "BATCH",
  "job_mode_setting": {
    "batch_frequency_interval": 10,
    "batch_frequency_unit": "MINUTE",
    "batch_overtime_interval": 10,
    "batch_overtime_unit": "MINUTE",
    "streaming_checkpoint_ttl_interval": 5
  },
  "output_table_ids": [
    "fb5fa744-bf09-40a4-be82-8cebd8a2df1d"
  ],
  "output_table_names": [
    "i_sec_hss_vul"
  ],
  "process_status": "CREATING",
  "script": "select * from security_alert limit 1",
  "status": "ENABLED",
  "update_by": "test_user",
  "update_time": 1768535283921
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
