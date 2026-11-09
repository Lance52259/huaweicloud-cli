# CreateAlertRule

This API is used to create an alert rule.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --alert_rule_name
    required    string    body    Alert rule name.
  --cu_quota_amount
    required    number    body    Quantity.
  --description
    required    string    body    Alert rule description.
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
  --output_table_id
    required    string    body    UUID
  --output_table_ids.[N]
    required    array<string>    body    UUID
  --output_table_names.[N]
    required    array<string>    body    Table name.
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
  --directory
    optional    string    body    Directory group.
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
  --job_output_setting.alert_custom_properties.{*}
    optional    string    body    Mapping table.
  --job_output_setting.alert_description
    optional    string    body    Alert description.
  --job_output_setting.alert_grouping
    optional    boolean    body    Group flag.
  --job_output_setting.alert_mapping.{*}
    optional    string    body    Mapping table.
  --job_output_setting.alert_name
    optional    string    body    Alert name.
  --job_output_setting.alert_remediation
    optional    string    body    Alert handling suggestion.
  --job_output_setting.alert_severity
    optional    string    body    **Definition**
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
  --job_output_setting.alert_suppression
    optional    boolean    body    Suppression flag.
  --job_output_setting.alert_type.{*}
    optional    string    body    Alert type mapping table.
  --job_output_setting.entity_extraction.{*}
    optional    string    body    Extracted entity.
  --job_output_setting.field_mapping.{*}
    optional    string    body    Field mapping.
  --output_table_name
    optional    string    body    Table name.
  --script
    optional    string    body    Job script.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateAlertRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateAlertRule/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alert_rule_name": "Alarm rule name.",
    "cu_quota_amount": 1,
    "description": "Host alert model.",
    "directory": "Directory group of HSS alert rules.",
    "environment": "PROD",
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
    "job_output_setting": {
      "alert_custom_properties": {
        "{*}": "value"
      },
      "alert_description": "A DDoS alert from source IP address {{src_ip}} to attack destination IP address {{dst_ip}}.",
      "alert_grouping": true,
      "alert_mapping": {
        "{*}": "value"
      },
      "alert_name": "A DDoS alert from source IP address {{src_ip}} to attack destination IP address {{dst_ip}}.",
      "alert_remediation": "Deny access from source IP address {{src_ip}}.",
      "alert_severity": "TIPS",
      "alert_suppression": true,
      "alert_type": {
        "{*}": "value"
      },
      "entity_extraction": {
        "{*}": "value"
      },
      "field_mapping": {
        "{*}": "value"
      }
    },
    "output_table_id": "00000000-0000-0000-0000-000000000000",
    "output_table_ids": [
      {}
    ],
    "output_table_name": "string",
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
hcloud SecMaster CreateAlertRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "alert_rule_id": "6cee978c-eced-46e0-9e58-b4712318aa73",
  "alert_rule_name": "test_create_alert_rule",
  "create_by": "c5dc81eef620481bb2f233fdcbd59868",
  "create_time": 1768544729555,
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "environment": "PROD",
  "job_mode": "BATCH",
  "job_mode_setting": {
    "batch_frequency_interval": 5,
    "batch_frequency_unit": "MINUTE",
    "batch_overtime_interval": 5,
    "batch_overtime_unit": "MINUTE",
    "field_not_null_policy": "LOOSE",
    "streaming_checkpoint_ttl_interval": 5
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_grouping": true,
    "alert_mapping": {},
    "alert_severity": "MEDIUM",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Testxxx",
      "category": "category",
      "dataclass_id": "e410ae50-43fa-343e-807a-a2a9edb8018e",
      "id": "9160fce3-ee04-38cd-b41d-db04c1037a58",
      "name": "Tccw"
    },
    "entity_extraction": {},
    "field_mapping": {
      "defense_type": "Server",
      "description": "test",
      "title": "test_alert"
    }
  },
  "output_table_id": "9179fc17-2376-48d2-9db6-963141ab293c",
  "output_table_ids": [
    "9179fc17-2376-48d2-9db6-963141ab293c"
  ],
  "output_table_names": [
    "security_alert"
  ],
  "process_status": "CREATING",
  "script": "select * from security_alert limit 1",
  "status": "ENABLED",
  "update_by": "c5dc81eef620481bb2f233fdcbd59868",
  "update_time": 1768544729327
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
