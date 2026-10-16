# ShowLatestInstanceHealthReport

Show latest instance health report info

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/health-report/{{instance_id}}/get-latest-instance-health-report`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowLatestInstanceHealthReport --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the diagnosis is successful
  start_at
    integer    The start time of the daily diagnostic interval (Unix timestamp), unit: milliseconds
  end_at
    integer    The end time of the daily diagnostic interval (Unix timestamp), unit: milliseconds
  task_id
    string    Task ID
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
  performance_stat.last_values.[N].metric
    string    Metric name
  performance_stat.last_values.[N].value
    number    Value
  performance_stat.last_values.[N].max_value
    number    Maximum value
  performance_stat.last_values.[N].normalized
    number    Normalized value
  performance_stat.last_values.[N].stage
    string    Current status
  performance_stat.last_values.[N].timestamp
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
    boolean    Whether analytical and statistical data is collected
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
  disk_stat.last_stat.[N].metric
    string    Metric name
  disk_stat.last_stat.[N].value
    number    Value
  disk_stat.last_stat.[N].max_value
    number    Maximum value
  disk_stat.last_stat.[N].normalized
    number    Normalized value
  disk_stat.last_stat.[N].stage
    string    Current status
  disk_stat.last_stat.[N].timestamp
    integer    Metric collection time
  disk_stat.analyze_success
    boolean    Whether analytical and statistical data is collected
  disk_stat.error_message
    string    Error message
  table_space_stat.database_top_resp.[N].top_data_list.[N].db_name
    string    Database name
  table_space_stat.database_top_resp.[N].top_data_list.[N].table_name
    string    Table name
  table_space_stat.database_top_resp.[N].top_data_list.[N].file
    number    File space, unit: MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].data
    number    Data space, unit: MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].free
    number    Free space, unit: MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].free_rate
    number    Free rate
  table_space_stat.database_top_resp.[N].top_data_list.[N].index
    number    Index space, unit: MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].rows_count
    integer    Rows
  table_space_stat.database_top_resp.[N].top_data_list.[N].time
    integer    Collect time
  table_space_stat.database_top_resp.[N].collect_timestamp
    integer    Collect timestamp
  table_space_stat.database_top_resp.[N].total_count
    integer    Total count
  table_space_stat.table_top_resp.[N].top_data_list.[N].db_name
    string    Database name
  table_space_stat.table_top_resp.[N].top_data_list.[N].table_name
    string    Table name
  table_space_stat.table_top_resp.[N].top_data_list.[N].file
    number    File space, unit: MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].data
    number    Data space, unit: MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].free
    number    Free space, unit: MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].free_rate
    number    Free rate
  table_space_stat.table_top_resp.[N].top_data_list.[N].index
    number    Index space, unit: MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].rows_count
    integer    Rows
  table_space_stat.table_top_resp.[N].top_data_list.[N].time
    integer    Collect time
  table_space_stat.table_top_resp.[N].collect_timestamp
    integer    Collect timestamp
  table_space_stat.table_top_resp.[N].total_count
    integer    Total count
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].db_name
    string    Database name
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].table_name
    string    Table name
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].file
    number    File space, unit: MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].data
    number    Data space, unit: MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].free
    number    Free space, unit: MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].free_rate
    number    Free rate
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].index
    number    Index space, unit: MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].rows_count
    integer    Rows
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].time
    integer    Collect time
  table_space_stat.rapid_growth_tables_resp.[N].threshold
    integer    threshold
  table_space_stat.rapid_growth_tables_resp.[N].last_diagnose_timestamp
    integer    Last diagnose timestamp
  table_space_stat.no_primary_tables_resp.[N].total_count
    integer    Total
  table_space_stat.no_primary_tables_resp.[N].last_diagnose_timestamp
    integer    Last diagnose timestamp
  table_space_stat.no_primary_tables_resp.[N].tables.[N].db_name
    string    Database name
  table_space_stat.no_primary_tables_resp.[N].tables.[N].table_name
    string    Table name
  table_space_stat.no_index_tables_resp.[N].total_count
    integer    Total
  table_space_stat.no_index_tables_resp.[N].last_diagnose_timestamp
    integer    Last diagnose timestamp
  table_space_stat.no_index_tables_resp.[N].tables.[N].db_name
    string    Database name
  table_space_stat.no_index_tables_resp.[N].tables.[N].table_name
    string    Table name
  table_space_stat.analyze_success
    boolean    Whether the statistical analysis was successful.
  table_space_stat.error_message
    string    Error message
  slow_log_stat.collect_slow_log
    boolean    Whether slow SQL queries are collected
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
    boolean    Whether analytical and statistical data is collected
  slow_log_stat.error_message
    string    Error message
  full_sql_stat.collect_full_sql
    boolean    Whether SQL Explorer data is collected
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
    boolean    Whether analytical and statistical data is collected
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
    boolean    Whether analytical and statistical data is collected
  inspection_stat.error_message
    string    Error message
  error_message
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "disk_stat": {
    "analyze_success": true,
    "error_message": "",
    "last_stat": [
      {
        "max_value": 11178,
        "metric": "qps",
        "normalized": 0.0108,
        "stage": "LIGHT",
        "timestamp": 1785254400,
        "value": 121.15
      }
    ],
    "peak_stats": [
      {
        "max_value": 11178,
        "metric": "qps",
        "normalized": 0.0108,
        "stage": "LIGHT",
        "timestamp": 1785254400,
        "value": 121.15
      }
    ],
    "ratio_stats": [
      {
        "critical_ratio": 0,
        "light_ratio": 1,
        "max_value": 11178,
        "medium_ratio": 0,
        "metric": "qps"
      }
    ]
  },
  "end_at": 1785297600000,
  "error_message": "",
  "full_sql_stat": {
    "analyze_success": true,
    "avg_cost_top_templates": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ],
    "collect_full_sql": true,
    "error_message": "",
    "execute_top_templates": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ],
    "sum_rows_examined_top_templates": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ]
  },
  "inspection_stat": {
    "analyze_success": true,
    "error_message": "",
    "inspection_score": [
      {
        "connection_rate": 0.72,
        "cpu_usage": 4.18,
        "critical": 0,
        "iops_usage": 0.04,
        "light": 0,
        "lost_points_detail_list": [
          {
            "lost_points": 0,
            "metric": "cpuUsage",
            "risk_level": "NORMAL"
          }
        ],
        "medium": 1,
        "mem_usage": 30.9,
        "score": 89.6667,
        "slow_sql_total": 290,
        "space_usage": 30.83,
        "thread_running": 4
      }
    ]
  },
  "instance_info": {
    "cpu": 2,
    "disk_size": 60,
    "disk_type": "CLOUDSSD",
    "engine": "mysql",
    "engine_version": "5.7",
    "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
    "instance_name": "rds-test",
    "master_node_id": "",
    "mem": 8,
    "project_id": "052041494800d57c2f02c00275b4c247",
    "tenant_id": "05204146e600d48f0f02c002850ec340"
  },
  "performance_stat": {
    "analyze_success": true,
    "error_message": "",
    "last_values": [
      {
        "max_value": 11178,
        "metric": "qps",
        "normalized": 0.0108,
        "stage": "LIGHT",
        "timestamp": 1785254400,
        "value": 121.15
      }
    ],
    "peak_stats": [
      {
        "max_value": 11178,
        "metric": "qps",
        "normalized": 0.0108,
        "stage": "LIGHT",
        "timestamp": 1785254400,
        "value": 121.15
      }
    ],
    "ratio_stats": [
      {
        "critical_ratio": 0,
        "light_ratio": 1,
        "max_value": 11178,
        "medium_ratio": 0,
        "metric": "qps"
      }
    ]
  },
  "slow_log_stat": {
    "analyze_success": true,
    "collect_slow_log": true,
    "error_message": "",
    "rows_examined_exceeding": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ],
    "top_avg_query_time_slow_logs": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ],
    "top_execute_slow_logs": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ],
    "top_max_query_time_slow_logs": [
      {
        "avg_query_time": 13.56,
        "avg_rows_examined": 118244094,
        "avg_rows_sent": 0,
        "databases": [
          "db_001"
        ],
        "max_query_time": 13.56,
        "max_rows_examined": 118244094,
        "max_rows_sent": 0,
        "sum_rows_examined": 118244094,
        "template": "SELECT sleep(?)",
        "template_id": "AAD913807ECE9C66",
        "times": 288
      }
    ]
  },
  "start_at": 1785211200000,
  "success": true,
  "summary_info": {
    "analysis_results": [
      {
        "reasons": [
          {
            "reason_code": "SLOW_LOG_EXIST",
            "reason_content": "Contain SLOW SQL",
            "suggestions": [
              {
                "suggestion_code": "SCALE_UP_INSTANCE",
                "suggestion_content": "upgrade instance"
              }
            ]
          }
        ],
        "risk_code": "SLOW_LOG_ISSUE",
        "risk_content": "SLOW SQL ISSUE",
        "risk_level": "WARNING"
      }
    ]
  },
  "table_space_stat": {
    "analyze_success": true,
    "database_top_resp": [
      {
        "collect_timestamp": 1785268978000,
        "top_data_list": [
          {
            "data": 3567.8281,
            "db_name": "db_001",
            "file": 4956.3908,
            "free": 1152,
            "free_rate": 0.2324,
            "index": 0.0156,
            "rows_count": 25926097,
            "table_name": "table_001",
            "time": 1785268978000
          }
        ],
        "total_count": 1
      }
    ],
    "error_message": "",
    "no_index_tables_resp": [
      {
        "last_diagnose_timestamp": 1785301271,
        "tables": [
          {
            "db_name": "db_001",
            "table_name": "table_001"
          }
        ],
        "total_count": 1
      }
    ],
    "no_primary_tables_resp": [
      {
        "last_diagnose_timestamp": 1785301271,
        "tables": [
          {
            "db_name": "db_001",
            "table_name": "table_001"
          }
        ],
        "total_count": 1
      }
    ],
    "rapid_growth_tables_resp": [
      {
        "last_diagnose_timestamp": 1785268978000,
        "tables": [
          {
            "data": 3567.8281,
            "db_name": "db_001",
            "file": 4956.3908,
            "free": 1152,
            "free_rate": 0.2324,
            "index": 0.0156,
            "rows_count": 25926097,
            "table_name": "table_001",
            "time": 1785268978000
          }
        ],
        "threshold": 1024
      }
    ],
    "table_top_resp": [
      {
        "collect_timestamp": 1785268978000,
        "top_data_list": [
          {
            "data": 3567.8281,
            "db_name": "db_001",
            "file": 4956.3908,
            "free": 1152,
            "free_rate": 0.2324,
            "index": 0.0156,
            "rows_count": 25926097,
            "table_name": "table_001",
            "time": 1785268978000
          }
        ],
        "total_count": 1
      }
    ]
  },
  "task_id": "064a09b5-a9b6-4c1f-968b-9cef3e67312b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
