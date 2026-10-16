# ShowAlertRule

This API is used to query an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/{{alert_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alert_rule_id
    required    string    path    Alert rule ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowAlertRule/v2 --cli-profile=profileName --project_id=value --alert_rule_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  alert_rule_id
    string    UUID
  alert_rule_name
    string    Alert rule name.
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
    string    Alert rule description.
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
  job_output_setting.alert_severity
    string    **Definition**
    Alert severity.
    - **TIPS**: informational
    - **LOW**: low risk
    - **MEDIUM**: medium risk
    - **HIGH**: high risk
    - **FATAL**: critical
    
    **Constraints**
    N/A
    **Range**
    - **TIPS**
    - **LOW**
    - **MEDIUM**
    - **HIGH**
    - **FATAL**
    
    **Default Value**
    N/A
  job_output_setting.alert_name
    string    Alert name.
  job_output_setting.alert_description
    string    Alert description.
  job_output_setting.alert_remediation
    string    Alert clearance.
  job_output_setting.alert_grouping
    boolean    Whether to group alerts.
  job_output_setting.alert_suppression
    boolean    Whether to suppress alerts.
  job_output_setting.alert_custom_properties.{*}
    string    Custom alert attributes.
  job_output_setting.alert_mapping.{*}
    string    Alert mapping.
  job_output_setting.alert_type.{*}
    string    Alert type.
  job_output_setting.dict_mapping.[N].dest_field_name
    string    Target field of the dictionary mapping.
  job_output_setting.dict_mapping.[N].table_id
    string    ID of the dimension table of the dictionary mapping object.
  job_output_setting.dict_mapping.[N].dic_map_name
    string    Dictionary mapping name.
  job_output_setting.dict_mapping.[N].src_filed_name
    string    Original field of the dictionary mapping.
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
    Alert rule processing error.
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
  "alert_rule_id": "a75fc53c-88dd-4e0d-966a-dcee7f1b330d",
  "alert_rule_name": "test_model",
  "create_by": "31a71935020041eca4e5126652f2623e",
  "create_time": 1729146003971,
  "delete_time": 0,
  "description": "test_description",
  "directory": "",
  "environment": "PROD",
  "job_mode": "STREAMING",
  "job_mode_setting": {
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 3,
    "streaming_checkpoint_ttl_unit": "MINUTE",
    "streaming_startup_mode": "REFRESH_NEW",
    "streaming_state_ttl_interval": 5,
    "streaming_state_ttl_unit": "MINUTE"
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_description": "{{hostName}}",
    "alert_grouping": true,
    "alert_mapping": {},
    "alert_name": "{{hostName}}",
    "alert_remediation": "",
    "alert_severity": "MEDIUM",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Public_Opinion",
      "category": "other",
      "dataclass_id": "7ac212d5-1733-3295-84e9-dea7a0d2dbb9",
      "id": "ac93dbd6cfa1f62f699c70a01b0af669",
      "name": "alert_type"
    },
    "entity_extraction": {
      "environment": "{\"environment.domain_id\":\"{{hostName}}\"}"
    },
    "field_mapping": {
      "description": "{{hostName}}",
      "severity": "MEDIUM",
      "title": "{{hostName}}"
    }
  },
  "output_table_id": "19b984a9-3088-4676-b308-c4c6cfd15648",
  "output_table_ids": [
    "19b984a9-3088-4676-b308-c4c6cfd15648"
  ],
  "output_table_name": "security_alert",
  "output_table_names": [
    "security_alert"
  ],
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "script": "select * from s_sec_hss_alarm",
  "status": "DISABLED",
  "update_by": "31a71935020041eca4e5126652f2623e",
  "update_time": 1767073080312
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
