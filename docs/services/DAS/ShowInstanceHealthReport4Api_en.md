# ShowInstanceHealthReport4Api

Show instance health report

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report/{{instance_id}}/get-instance-health-report`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --task_id
    required    string    query    Task ID
```

## Examples

```bash
hcloud DAS ShowInstanceHealthReport4Api --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the daily report diagnosis was successful
  start_at
    integer    Start time of daily report diagnostic interval (Unix timestamp), in milliseconds
  end_at
    integer    End time of daily report diagnostic interval (Unix timestamp), in milliseconds
  task_id
    string    Report ID
  summary_info.analysis_results.[N].risk_code
    string    Risk code
  summary_info.analysis_results.[N].risk_level
    string    Risk level
  summary_info.analysis_results.[N].risk_content
    string    Risk content
  summary_info.analysis_results.[N].reasons.[N].reason_code
    string    Possible cause code
  summary_info.analysis_results.[N].reasons.[N].reason_content
    string    Possible cause content
  summary_info.analysis_results.[N].reasons.[N].suggestions.[N].suggestion_code
    string    Suggestion codes
  summary_info.analysis_results.[N].reasons.[N].suggestions.[N].suggestion_content
    string    Suggestion content
  summary_info.health_rank
    string    health rank
  instance_info.tenant_id
    string    Account ID
  instance_info.project_id
    string    Project ID
  instance_info.instance_id
    string    Instance ID
  instance_info.master_node_id
    string    Primary node ID
  instance_info.instance_name
    string    Instance name
  instance_info.cpu
    integer    Number of CPU cores of an instance
  instance_info.mem
    integer    Instance memory size
  instance_info.disk_size
    integer    Disk size
  instance_info.disk_type
    string    Disk type
  instance_info.engine
    string    DB engine
  instance_info.engine_version
    string    DB engine kernel version
  performance_stat.peak_stats.[N].metric
    string    Metric name
  performance_stat.peak_stats.[N].value
    number    Value
  performance_stat.peak_stats.[N].max_value
    number    Maximum value
  performance_stat.peak_stats.[N].normalized
    number    Normalized value
  performance_stat.peak_stats.[N].stage
    string    Current status
  performance_stat.peak_stats.[N].timestamp
    integer    Metric collection time
  performance_stat.ratio_stats.[N].metric
    string    Metric name
  performance_stat.ratio_stats.[N].max_value
    number    Maximum value
  performance_stat.ratio_stats.[N].critical_ratio
    number    Critical ratio
  performance_stat.ratio_stats.[N].medium_ratio
    number    Medium ratio
  performance_stat.ratio_stats.[N].light_ratio
    number    Light ratio
  performance_stat.analyze_success
    boolean    Whether statistical analysis was successful
  performance_stat.error_message
    string    Error message
  disk_stat.peak_stats.[N].metric
    string    Metric name
  disk_stat.peak_stats.[N].value
    number    Value
  disk_stat.peak_stats.[N].max_value
    number    Maximum value
  disk_stat.peak_stats.[N].normalized
    number    Normalized value
  disk_stat.peak_stats.[N].stage
    string    Current status
  disk_stat.peak_stats.[N].timestamp
    integer    Metric collection time
  disk_stat.ratio_stats.[N].metric
    string    Metric name
  disk_stat.ratio_stats.[N].max_value
    number    Maximum value
  disk_stat.ratio_stats.[N].critical_ratio
    number    Critical ratio
  disk_stat.ratio_stats.[N].medium_ratio
    number    Medium ratio
  disk_stat.ratio_stats.[N].light_ratio
    number    Light ratio
  disk_stat.analyze_success
    boolean    Whether statistical analysis was successful
  disk_stat.error_message
    string    Error message
  table_space_stat.size_top.[N].database
    string    Database name
  table_space_stat.size_top.[N].table
    string    Table name
  table_space_stat.size_top.[N].db_engine
    string    DB engine
  table_space_stat.size_top.[N].table_size
    integer    Table size
  table_space_stat.size_top.[N].data_size
    integer    Data size
  table_space_stat.size_top.[N].index_size
    integer    Index size
  table_space_stat.size_top.[N].rows
    integer    Number of rows
  table_space_stat.rows_top.[N].database
    string    Database name
  table_space_stat.rows_top.[N].table
    string    Table name
  table_space_stat.rows_top.[N].db_engine
    string    DB engine
  table_space_stat.rows_top.[N].table_size
    integer    Table size
  table_space_stat.rows_top.[N].data_size
    integer    Data size
  table_space_stat.rows_top.[N].index_size
    integer    Index size
  table_space_stat.rows_top.[N].rows
    integer    Number of rows
  table_space_stat.size_incr_top.[N].database
    string    Database name
  table_space_stat.size_incr_top.[N].table
    string    Table name
  table_space_stat.size_incr_top.[N].increment
    integer    Increment
  table_space_stat.size_incr_top.[N].analyze_success
    boolean    Whether analytical and statistical data is collected
  table_space_stat.size_incr_top.[N].error_message
    string    Error message
  table_space_stat.rows_incr_top.[N].database
    string    Database name
  table_space_stat.rows_incr_top.[N].table
    string    Table name
  table_space_stat.rows_incr_top.[N].increment
    integer    Increment
  table_space_stat.rows_incr_top.[N].analyze_success
    boolean    Whether analytical and statistical data is collected
  table_space_stat.rows_incr_top.[N].error_message
    string    Error message
  table_space_stat.analyze_success
    boolean    Whether statistical analysis was successful
  table_space_stat.error_message
    string    Error message
  slow_log_stat.collect_slow_log
    boolean    collect slow log
  slow_log_stat.top_execute_slow_logs.[N].template_id
    string    Template ID
  slow_log_stat.top_execute_slow_logs.[N].template
    string    Template content
  slow_log_stat.top_execute_slow_logs.[N].databases.[N]
    array<string>    Database list
  slow_log_stat.top_execute_slow_logs.[N].times
    integer    Execution times
  slow_log_stat.top_execute_slow_logs.[N].avg_query_time
    number    Average execution time
  slow_log_stat.top_execute_slow_logs.[N].max_query_time
    number    Maximum execution time
  slow_log_stat.top_execute_slow_logs.[N].avg_rows_examined
    number    Average rows scanned
  slow_log_stat.top_execute_slow_logs.[N].max_rows_examined
    number    Maximum rows scanned
  slow_log_stat.top_execute_slow_logs.[N].sum_rows_examined
    number    Total rows scanned
  slow_log_stat.top_execute_slow_logs.[N].avg_rows_sent
    number    Average rows returned
  slow_log_stat.top_execute_slow_logs.[N].max_rows_sent
    number    Maximum rows returned
  slow_log_stat.top_avg_query_time_slow_logs.[N].template_id
    string    Template ID
  slow_log_stat.top_avg_query_time_slow_logs.[N].template
    string    Template content
  slow_log_stat.top_avg_query_time_slow_logs.[N].databases.[N]
    array<string>    Database list
  slow_log_stat.top_avg_query_time_slow_logs.[N].times
    integer    Execution times
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_query_time
    number    Average execution time
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_query_time
    number    Maximum execution time
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_rows_examined
    number    Average rows scanned
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_rows_examined
    number    Maximum rows scanned
  slow_log_stat.top_avg_query_time_slow_logs.[N].sum_rows_examined
    number    Total rows scanned
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_rows_sent
    number    Average rows returned
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_rows_sent
    number    Maximum rows returned
  slow_log_stat.top_max_query_time_slow_logs.[N].template_id
    string    Template ID
  slow_log_stat.top_max_query_time_slow_logs.[N].template
    string    Template content
  slow_log_stat.top_max_query_time_slow_logs.[N].databases.[N]
    array<string>    Database list
  slow_log_stat.top_max_query_time_slow_logs.[N].times
    integer    Execution times
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_query_time
    number    Average execution time
  slow_log_stat.top_max_query_time_slow_logs.[N].max_query_time
    number    Maximum execution time
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_rows_examined
    number    Average rows scanned
  slow_log_stat.top_max_query_time_slow_logs.[N].max_rows_examined
    number    Maximum rows scanned
  slow_log_stat.top_max_query_time_slow_logs.[N].sum_rows_examined
    number    Total rows scanned
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_rows_sent
    number    Average rows returned
  slow_log_stat.top_max_query_time_slow_logs.[N].max_rows_sent
    number    Maximum rows returned
  slow_log_stat.rows_examined_exceeding.[N].template_id
    string    Template ID
  slow_log_stat.rows_examined_exceeding.[N].template
    string    Template content
  slow_log_stat.rows_examined_exceeding.[N].databases.[N]
    array<string>    Database list
  slow_log_stat.rows_examined_exceeding.[N].times
    integer    Execution times
  slow_log_stat.rows_examined_exceeding.[N].avg_query_time
    number    Average execution time
  slow_log_stat.rows_examined_exceeding.[N].max_query_time
    number    Maximum execution time
  slow_log_stat.rows_examined_exceeding.[N].avg_rows_examined
    number    Average rows scanned
  slow_log_stat.rows_examined_exceeding.[N].max_rows_examined
    number    Maximum rows scanned
  slow_log_stat.rows_examined_exceeding.[N].sum_rows_examined
    number    Total rows scanned
  slow_log_stat.rows_examined_exceeding.[N].avg_rows_sent
    number    Average rows returned
  slow_log_stat.rows_examined_exceeding.[N].max_rows_sent
    number    Maximum rows returned
  slow_log_stat.analyze_success
    boolean    Whether statistical analysis was successful
  slow_log_stat.error_message
    string    Error message
  full_sql_stat.collect_full_sql
    boolean    collect full sql
  full_sql_stat.execute_top_templates.[N].template_id
    string    Template ID
  full_sql_stat.execute_top_templates.[N].template
    string    Template content
  full_sql_stat.execute_top_templates.[N].databases.[N]
    array<string>    Database list
  full_sql_stat.execute_top_templates.[N].times
    integer    Execution times
  full_sql_stat.execute_top_templates.[N].avg_query_time
    number    Average execution time
  full_sql_stat.execute_top_templates.[N].max_query_time
    number    Maximum execution time
  full_sql_stat.execute_top_templates.[N].avg_rows_examined
    number    Average rows scanned
  full_sql_stat.execute_top_templates.[N].max_rows_examined
    number    Maximum rows scanned
  full_sql_stat.execute_top_templates.[N].sum_rows_examined
    number    Total rows scanned
  full_sql_stat.execute_top_templates.[N].avg_rows_sent
    number    Average rows returned
  full_sql_stat.execute_top_templates.[N].max_rows_sent
    number    Maximum rows returned
  full_sql_stat.sum_rows_examined_top_templates.[N].template_id
    string    Template ID
  full_sql_stat.sum_rows_examined_top_templates.[N].template
    string    Template content
  full_sql_stat.sum_rows_examined_top_templates.[N].databases.[N]
    array<string>    Database list
  full_sql_stat.sum_rows_examined_top_templates.[N].times
    integer    Execution times
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_query_time
    number    Average execution time
  full_sql_stat.sum_rows_examined_top_templates.[N].max_query_time
    number    Maximum execution time
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_rows_examined
    number    Average rows scanned
  full_sql_stat.sum_rows_examined_top_templates.[N].max_rows_examined
    number    Maximum rows scanned
  full_sql_stat.sum_rows_examined_top_templates.[N].sum_rows_examined
    number    Total rows scanned
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_rows_sent
    number    Average rows returned
  full_sql_stat.sum_rows_examined_top_templates.[N].max_rows_sent
    number    Maximum rows returned
  full_sql_stat.avg_cost_top_templates.[N].template_id
    string    Template ID
  full_sql_stat.avg_cost_top_templates.[N].template
    string    Template content
  full_sql_stat.avg_cost_top_templates.[N].databases.[N]
    array<string>    Database list
  full_sql_stat.avg_cost_top_templates.[N].times
    integer    Execution times
  full_sql_stat.avg_cost_top_templates.[N].avg_query_time
    number    Average execution time
  full_sql_stat.avg_cost_top_templates.[N].max_query_time
    number    Maximum execution time
  full_sql_stat.avg_cost_top_templates.[N].avg_rows_examined
    number    Average rows scanned
  full_sql_stat.avg_cost_top_templates.[N].max_rows_examined
    number    Maximum rows scanned
  full_sql_stat.avg_cost_top_templates.[N].sum_rows_examined
    number    Total rows scanned
  full_sql_stat.avg_cost_top_templates.[N].avg_rows_sent
    number    Average rows returned
  full_sql_stat.avg_cost_top_templates.[N].max_rows_sent
    number    Maximum rows returned
  full_sql_stat.analyze_success
    boolean    Whether statistical analysis was successful
  full_sql_stat.error_message
    string    Error message
  inspection_stat.inspection_score.[N].score
    number    Score
  inspection_stat.inspection_score.[N].critical
    integer    Major event
  inspection_stat.inspection_score.[N].medium
    integer    Warning
  inspection_stat.inspection_score.[N].light
    integer    Optimization
  inspection_stat.inspection_score.[N].cpu_usage
    number    CPU usage
  inspection_stat.inspection_score.[N].mem_usage
    number    Memory usage
  inspection_stat.inspection_score.[N].space_usage
    number    Space usage
  inspection_stat.inspection_score.[N].connection_rate
    number    Connection usage
  inspection_stat.inspection_score.[N].iops_usage
    number    IOPS usage
  inspection_stat.inspection_score.[N].thread_running
    number    Active session
  inspection_stat.inspection_score.[N].slow_sql_total
    integer    Slow SQL queries
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].metric
    string    Score deduction item
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].lost_points
    number    Deducted score
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].risk_level
    string    Event level
  inspection_stat.analyze_success
    boolean    Whether statistical analysis was successful
  inspection_stat.error_message
    string    Error message
  error_message
    string    Error message
  suffix_uri
    string    Report link
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
