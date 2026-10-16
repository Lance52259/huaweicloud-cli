# ShowAlertRuleTemplate

This API is used to view an alert rule template.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/alert-rules/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    Alert rule template ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowAlertRuleTemplate/v2 --cli-profile=profileName --project_id=value --template_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  accumulated_times
    integer    Accumulated times.
  create_by
    string    UUID
  create_time
    integer    Timestamp, in ms.
  cu_quota_amount
    number    Quantity.
  description
    string    Alert rule template description.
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
  job_output_setting.alert_custom_properties.{*}
    string    Mapping table.
  job_output_setting.alert_description
    string    Alert description.
  job_output_setting.alert_grouping
    boolean    Group flag.
  job_output_setting.alert_mapping.{*}
    string    Mapping table.
  job_output_setting.alert_name
    string    Alert name.
  job_output_setting.alert_remediation
    string    Alert handling suggestion.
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
  job_output_setting.alert_suppression
    boolean    Suppression flag.
  job_output_setting.alert_type.{*}
    string    Alert type mapping table.
  job_output_setting.entity_extraction.{*}
    string    Extracted entity.
  job_output_setting.field_mapping.{*}
    string    Field mapping.
  process_error
    string    **Definition**
    Processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  process_status
    string    **Definition**
    Handling status.
    - **COMPLETED**: completed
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
  query_type
    string    **Definition**
    Query type.
    - **SQL**: SQL query
    - **CBSL**: CBSL query
    
    **Constraints**
    N/A
    **Range**
    - SQL
    - CBSL
    
    **Default Value**
    N/A
  script
    string    Script.
  status
    string    **Definition**
    Status.
    - **ENABLED**
    - **DISABLED**
    
    **Constraints**
    N/A
    **Range**
    - ENABLED
    - DISABLED
    
    **Default Value**
    N/A
  table_name
    string    Table name.
  template_id
    string    UUID
  template_name
    string    Template name.
  triggers.[N].accumulated_times
    integer    Accumulated times.
  triggers.[N].expression
    string    Expression.
  triggers.[N].job_id
    string    UUID
  triggers.[N].mode
    string    **Definition**
    Mode.
    - **COUNT**: counting
    
    **Constraints**
    N/A
    **Range**
    - COUNT
    
    **Default Value**
    N/A
  triggers.[N].operator
    string    **Definition**
    Operator type.
    - **GT**: greater than
    - **LT**: less than
    - **EQ**: equal to
    - **NE**: not equal to
    
    **Constraints**
    N/A
    **Range**
    - GT
    - LT
    - EQ
    - NE
    
    **Default Value**
    N/A
  triggers.[N].severity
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
  update_by
    string    UUID
  update_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accumulated_times": 1,
  "create_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "create_time": 1676447828369,
  "cu_quota_amount": 0,
  "description": "test",
  "environment": "PROD",
  "job_mode": "SEARCH",
  "job_mode_setting": {
    "search_delay_interval": 1,
    "search_delay_unit": "MINUTE",
    "search_frequency_interval": 5,
    "search_frequency_unit": "MINUTE",
    "search_period_interval": 5,
    "search_period_unit": "MINUTE"
  },
  "job_output_setting": {
    "alert_custom_properties": {},
    "alert_description": "{\"ipList\":\"{{network_list.dest_ip}}\",\"resource_list_name\":\"{{resource_list_name}}\",\"appendInfo.process_info\":\"{{appendInfo.process_info}}\",\"appendInfo.file_info\":\"{{appendInfo.file_info}}\",\"appendInfo.malware_info\":\"{{appendInfo.malware_info}}\"}",
    "alert_grouping": false,
    "alert_mapping": {
      "network_list_dest_ip": "{{dest_ip__}}",
      "network_list_src_ip": "{{src_ip__}}",
      "resource_domain_id": "{{dest_asset.domain.id}}",
      "resource_list_id": "{{hostUuid}}",
      "resource_list_name": "{{hostName}}",
      "resource_list_provider": "ecs",
      "resource_list_type": "cloudservers"
    },
    "alert_name": "{{resource_list_name}} rootkit",
    "alert_remediation": "test_remediation",
    "alert_severity": "FATAL",
    "alert_suppression": false,
    "alert_type": {
      "business_code": "Rootkit",
      "category": "malware",
      "dataclass_id": "5efeb443-980d-3c09-b266-8e266c69b9fb",
      "id": "b03166f1b63f021663d9889c6274c27e",
      "name": "Rootkit"
    },
    "entity_extraction": {}
  },
  "process_status": "COMPLETED",
  "query_type": "SQL",
  "script": "appendInfo.event_type=1010 | select ipList,appendInfo.network_info.remote_address,appendInfo.network_info.remote_port,appendInfo.network_info.local_address,appendInfo.network_info.local_port,dest_asset.domain.id as resource_list_domain_id,hostUuid as resource_list_id,hostName as resource_list_name, trim('cloudservers') as resource_list_type,trim('ecs') as resource_list_provider,trim('hss') as data_source_product_feature,appendInfo.process_info.process_cmdline as process_process_cmdline",
  "status": "ENABLED",
  "table_name": "sec-hss-alarm",
  "template_id": "6affbf57-23e4-4482-a023-b4e47a3df485",
  "template_name": "rootkit",
  "triggers": [
    {
      "accumulated_times": 1,
      "expression": "0",
      "mode": "COUNT",
      "operator": "GT",
      "severity": "FATAL"
    }
  ],
  "update_by": "b40b54b1f27a4224aa0c95ede5b5a46a",
  "update_time": 1676447828522
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
