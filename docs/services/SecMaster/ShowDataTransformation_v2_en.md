# ShowDataTransformation

This API is used to view a data processing job.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations/{{data_transformation_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data_transformation_id
    required    string    path    Data conversion ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowDataTransformation/v2 --cli-profile=profileName --project_id=value --data_transformation_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "create_by": "31a71935020041eca4e5126652f2623e",
  "create_time": 1709610480789,
  "data_transformation_id": "ecd9d9c1-6a35-45ab-92ce-e4f8ce4c9119",
  "data_transformation_name": "job_sec_waf_access",
  "delete_time": 0,
  "description": "test",
  "directory": "test",
  "environment": "PROD",
  "job_mode": "STREAMING",
  "job_mode_setting": {
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 10,
    "streaming_checkpoint_ttl_unit": "MINUTE",
    "streaming_startup_mode": "REFRESH_NEW",
    "streaming_state_ttl_interval": 10,
    "streaming_state_ttl_unit": "MINUTE"
  },
  "output_table_id": "96c0b2f1-57db-4ba6-8039-24ab39717aaf",
  "output_table_ids": [
    "96c0b2f1-57db-4ba6-8039-24ab39717aaf"
  ],
  "output_table_name": "i_sec_waf_access",
  "output_table_names": [
    "i_sec_waf_access"
  ],
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "script": "SELECT * FROM s_sec_waf_access",
  "status": "ENABLED",
  "update_by": "31a71935020041eca4e5126652f2623e",
  "update_time": 1768459560157
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
