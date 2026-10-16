# ShowLatestInstanceHealthReport

获取最新的数据库健康日报内容

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/health-report/{{instance_id}}/get-latest-instance-health-report`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DAS ShowLatestInstanceHealthReport --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    日报诊断是否成功
  start_at
    integer    日报诊断区间的起始时间（Unix timestamp），单位：毫秒
  end_at
    integer    日报诊断区间的结束时间（Unix timestamp），单位：毫秒
  task_id
    string    报告ID
  summary_info.analysis_results.[N].risk_code
    string    风险点编码
  summary_info.analysis_results.[N].risk_level
    string    风险点级别
  summary_info.analysis_results.[N].risk_content
    string    风险点内容
  summary_info.analysis_results.[N].reasons.[N].reason_code
    string    可能原因编码
  summary_info.analysis_results.[N].reasons.[N].reason_content
    string    可能原因内容
  summary_info.analysis_results.[N].reasons.[N].suggestions.[N].suggestion_code
    string    建议优化措施编码
  summary_info.analysis_results.[N].reasons.[N].suggestions.[N].suggestion_content
    string    建议优化措施
  instance_info.tenant_id
    string    账号ID。
  instance_info.project_id
    string    项目ID。
  instance_info.instance_id
    string    实例ID。
  instance_info.master_node_id
    string    主节点ID。
  instance_info.instance_name
    string    实例名称。
  instance_info.cpu
    integer    实例cpu核数。
  instance_info.mem
    integer    实例内存大小。
  instance_info.disk_size
    integer    磁盘大小。
  instance_info.disk_type
    string    磁盘类型。
  instance_info.engine
    string    实例引擎类型。
  instance_info.engine_version
    string    引擎内核版本。
  performance_stat.peak_stats.[N].metric
    string    指标名。
  performance_stat.peak_stats.[N].value
    number    数值。
  performance_stat.peak_stats.[N].max_value
    number    最大值。
  performance_stat.peak_stats.[N].normalized
    number    归一化值。
  performance_stat.peak_stats.[N].stage
    string    当前状态。
  performance_stat.peak_stats.[N].timestamp
    integer    指标采集时间。
  performance_stat.last_values.[N].metric
    string    指标名。
  performance_stat.last_values.[N].value
    number    数值。
  performance_stat.last_values.[N].max_value
    number    最大值。
  performance_stat.last_values.[N].normalized
    number    归一化值。
  performance_stat.last_values.[N].stage
    string    当前状态。
  performance_stat.last_values.[N].timestamp
    integer    指标采集时间。
  performance_stat.ratio_stats.[N].metric
    string    指标名。
  performance_stat.ratio_stats.[N].max_value
    number    最大值。
  performance_stat.ratio_stats.[N].critical_ratio
    number    高水位占比。
  performance_stat.ratio_stats.[N].medium_ratio
    number    中水位占比。
  performance_stat.ratio_stats.[N].light_ratio
    number    低水位占比。
  performance_stat.analyze_success
    boolean    统计分析是否成功。
  performance_stat.error_message
    string    错误信息。
  disk_stat.peak_stats.[N].metric
    string    指标名。
  disk_stat.peak_stats.[N].value
    number    数值。
  disk_stat.peak_stats.[N].max_value
    number    最大值。
  disk_stat.peak_stats.[N].normalized
    number    归一化值。
  disk_stat.peak_stats.[N].stage
    string    当前状态。
  disk_stat.peak_stats.[N].timestamp
    integer    指标采集时间。
  disk_stat.ratio_stats.[N].metric
    string    指标名。
  disk_stat.ratio_stats.[N].max_value
    number    最大值。
  disk_stat.ratio_stats.[N].critical_ratio
    number    高水位占比。
  disk_stat.ratio_stats.[N].medium_ratio
    number    中水位占比。
  disk_stat.ratio_stats.[N].light_ratio
    number    低水位占比。
  disk_stat.last_stat.[N].metric
    string    指标名。
  disk_stat.last_stat.[N].value
    number    数值。
  disk_stat.last_stat.[N].max_value
    number    最大值。
  disk_stat.last_stat.[N].normalized
    number    归一化值。
  disk_stat.last_stat.[N].stage
    string    当前状态。
  disk_stat.last_stat.[N].timestamp
    integer    指标采集时间。
  disk_stat.analyze_success
    boolean    统计分析是否成功。
  disk_stat.error_message
    string    错误信息。
  table_space_stat.database_top_resp.[N].top_data_list.[N].db_name
    string    库名
  table_space_stat.database_top_resp.[N].top_data_list.[N].table_name
    string    表名
  table_space_stat.database_top_resp.[N].top_data_list.[N].file
    number    物理文件大小，单位MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].data
    number    数据空间，单位MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].free
    number    碎片空间，单位MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].free_rate
    number    碎片率
  table_space_stat.database_top_resp.[N].top_data_list.[N].index
    number    索引空间，单位MB
  table_space_stat.database_top_resp.[N].top_data_list.[N].rows_count
    integer    行数
  table_space_stat.database_top_resp.[N].top_data_list.[N].time
    integer    采集时间
  table_space_stat.database_top_resp.[N].collect_timestamp
    integer    采集时间
  table_space_stat.database_top_resp.[N].total_count
    integer    总大小。
  table_space_stat.table_top_resp.[N].top_data_list.[N].db_name
    string    库名
  table_space_stat.table_top_resp.[N].top_data_list.[N].table_name
    string    表名
  table_space_stat.table_top_resp.[N].top_data_list.[N].file
    number    物理文件大小，单位MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].data
    number    数据空间，单位MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].free
    number    碎片空间，单位MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].free_rate
    number    碎片率
  table_space_stat.table_top_resp.[N].top_data_list.[N].index
    number    索引空间，单位MB
  table_space_stat.table_top_resp.[N].top_data_list.[N].rows_count
    integer    行数
  table_space_stat.table_top_resp.[N].top_data_list.[N].time
    integer    采集时间
  table_space_stat.table_top_resp.[N].collect_timestamp
    integer    采集时间
  table_space_stat.table_top_resp.[N].total_count
    integer    总大小。
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].db_name
    string    库名
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].table_name
    string    表名
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].file
    number    物理文件大小，单位MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].data
    number    数据空间，单位MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].free
    number    碎片空间，单位MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].free_rate
    number    碎片率
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].index
    number    索引空间，单位MB
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].rows_count
    integer    行数
  table_space_stat.rapid_growth_tables_resp.[N].tables.[N].time
    integer    采集时间
  table_space_stat.rapid_growth_tables_resp.[N].threshold
    integer    阈值。
  table_space_stat.rapid_growth_tables_resp.[N].last_diagnose_timestamp
    integer    上次诊断时间。
  table_space_stat.no_primary_tables_resp.[N].total_count
    integer    总数。
  table_space_stat.no_primary_tables_resp.[N].last_diagnose_timestamp
    integer    最近诊断时间。
  table_space_stat.no_primary_tables_resp.[N].tables.[N].db_name
    string    库名。
  table_space_stat.no_primary_tables_resp.[N].tables.[N].table_name
    string    表名。
  table_space_stat.no_index_tables_resp.[N].total_count
    integer    总数。
  table_space_stat.no_index_tables_resp.[N].last_diagnose_timestamp
    integer    最近诊断时间。
  table_space_stat.no_index_tables_resp.[N].tables.[N].db_name
    string    库名。
  table_space_stat.no_index_tables_resp.[N].tables.[N].table_name
    string    表名。
  table_space_stat.analyze_success
    boolean    统计分析是否成功。
  table_space_stat.error_message
    string    错误信息。
  slow_log_stat.collect_slow_log
    boolean    是否收集慢SQL。
  slow_log_stat.top_execute_slow_logs.[N].template_id
    string    模版ID。
  slow_log_stat.top_execute_slow_logs.[N].template
    string    模版内容。
  slow_log_stat.top_execute_slow_logs.[N].databases.[N]
    array<string>    数据库列表。
  slow_log_stat.top_execute_slow_logs.[N].times
    integer    执行次数。
  slow_log_stat.top_execute_slow_logs.[N].avg_query_time
    number    平均执行时间。
  slow_log_stat.top_execute_slow_logs.[N].max_query_time
    number    最大执行时间。
  slow_log_stat.top_execute_slow_logs.[N].avg_rows_examined
    number    平均扫描行数。
  slow_log_stat.top_execute_slow_logs.[N].max_rows_examined
    number    最大扫描行数。
  slow_log_stat.top_execute_slow_logs.[N].sum_rows_examined
    number    总扫描行数。
  slow_log_stat.top_execute_slow_logs.[N].avg_rows_sent
    number    平均返回行数。
  slow_log_stat.top_execute_slow_logs.[N].max_rows_sent
    number    最大返回行数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].template_id
    string    模版ID。
  slow_log_stat.top_avg_query_time_slow_logs.[N].template
    string    模版内容。
  slow_log_stat.top_avg_query_time_slow_logs.[N].databases.[N]
    array<string>    数据库列表。
  slow_log_stat.top_avg_query_time_slow_logs.[N].times
    integer    执行次数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_query_time
    number    平均执行时间。
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_query_time
    number    最大执行时间。
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_rows_examined
    number    平均扫描行数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_rows_examined
    number    最大扫描行数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].sum_rows_examined
    number    总扫描行数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].avg_rows_sent
    number    平均返回行数。
  slow_log_stat.top_avg_query_time_slow_logs.[N].max_rows_sent
    number    最大返回行数。
  slow_log_stat.top_max_query_time_slow_logs.[N].template_id
    string    模版ID。
  slow_log_stat.top_max_query_time_slow_logs.[N].template
    string    模版内容。
  slow_log_stat.top_max_query_time_slow_logs.[N].databases.[N]
    array<string>    数据库列表。
  slow_log_stat.top_max_query_time_slow_logs.[N].times
    integer    执行次数。
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_query_time
    number    平均执行时间。
  slow_log_stat.top_max_query_time_slow_logs.[N].max_query_time
    number    最大执行时间。
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_rows_examined
    number    平均扫描行数。
  slow_log_stat.top_max_query_time_slow_logs.[N].max_rows_examined
    number    最大扫描行数。
  slow_log_stat.top_max_query_time_slow_logs.[N].sum_rows_examined
    number    总扫描行数。
  slow_log_stat.top_max_query_time_slow_logs.[N].avg_rows_sent
    number    平均返回行数。
  slow_log_stat.top_max_query_time_slow_logs.[N].max_rows_sent
    number    最大返回行数。
  slow_log_stat.rows_examined_exceeding.[N].template_id
    string    模版ID。
  slow_log_stat.rows_examined_exceeding.[N].template
    string    模版内容。
  slow_log_stat.rows_examined_exceeding.[N].databases.[N]
    array<string>    数据库列表。
  slow_log_stat.rows_examined_exceeding.[N].times
    integer    执行次数。
  slow_log_stat.rows_examined_exceeding.[N].avg_query_time
    number    平均执行时间。
  slow_log_stat.rows_examined_exceeding.[N].max_query_time
    number    最大执行时间。
  slow_log_stat.rows_examined_exceeding.[N].avg_rows_examined
    number    平均扫描行数。
  slow_log_stat.rows_examined_exceeding.[N].max_rows_examined
    number    最大扫描行数。
  slow_log_stat.rows_examined_exceeding.[N].sum_rows_examined
    number    总扫描行数。
  slow_log_stat.rows_examined_exceeding.[N].avg_rows_sent
    number    平均返回行数。
  slow_log_stat.rows_examined_exceeding.[N].max_rows_sent
    number    最大返回行数。
  slow_log_stat.analyze_success
    boolean    统计分析是否成功。
  slow_log_stat.error_message
    string    错误信息。
  full_sql_stat.collect_full_sql
    boolean    是否收集全量SQL。
  full_sql_stat.execute_top_templates.[N].template_id
    string    模版ID。
  full_sql_stat.execute_top_templates.[N].template
    string    模版内容。
  full_sql_stat.execute_top_templates.[N].databases.[N]
    array<string>    数据库列表。
  full_sql_stat.execute_top_templates.[N].times
    integer    执行次数。
  full_sql_stat.execute_top_templates.[N].avg_query_time
    number    平均执行时间。
  full_sql_stat.execute_top_templates.[N].max_query_time
    number    最大执行时间。
  full_sql_stat.execute_top_templates.[N].avg_rows_examined
    number    平均扫描行数。
  full_sql_stat.execute_top_templates.[N].max_rows_examined
    number    最大扫描行数。
  full_sql_stat.execute_top_templates.[N].sum_rows_examined
    number    总扫描行数。
  full_sql_stat.execute_top_templates.[N].avg_rows_sent
    number    平均返回行数。
  full_sql_stat.execute_top_templates.[N].max_rows_sent
    number    最大返回行数。
  full_sql_stat.sum_rows_examined_top_templates.[N].template_id
    string    模版ID。
  full_sql_stat.sum_rows_examined_top_templates.[N].template
    string    模版内容。
  full_sql_stat.sum_rows_examined_top_templates.[N].databases.[N]
    array<string>    数据库列表。
  full_sql_stat.sum_rows_examined_top_templates.[N].times
    integer    执行次数。
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_query_time
    number    平均执行时间。
  full_sql_stat.sum_rows_examined_top_templates.[N].max_query_time
    number    最大执行时间。
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_rows_examined
    number    平均扫描行数。
  full_sql_stat.sum_rows_examined_top_templates.[N].max_rows_examined
    number    最大扫描行数。
  full_sql_stat.sum_rows_examined_top_templates.[N].sum_rows_examined
    number    总扫描行数。
  full_sql_stat.sum_rows_examined_top_templates.[N].avg_rows_sent
    number    平均返回行数。
  full_sql_stat.sum_rows_examined_top_templates.[N].max_rows_sent
    number    最大返回行数。
  full_sql_stat.avg_cost_top_templates.[N].template_id
    string    模版ID。
  full_sql_stat.avg_cost_top_templates.[N].template
    string    模版内容。
  full_sql_stat.avg_cost_top_templates.[N].databases.[N]
    array<string>    数据库列表。
  full_sql_stat.avg_cost_top_templates.[N].times
    integer    执行次数。
  full_sql_stat.avg_cost_top_templates.[N].avg_query_time
    number    平均执行时间。
  full_sql_stat.avg_cost_top_templates.[N].max_query_time
    number    最大执行时间。
  full_sql_stat.avg_cost_top_templates.[N].avg_rows_examined
    number    平均扫描行数。
  full_sql_stat.avg_cost_top_templates.[N].max_rows_examined
    number    最大扫描行数。
  full_sql_stat.avg_cost_top_templates.[N].sum_rows_examined
    number    总扫描行数。
  full_sql_stat.avg_cost_top_templates.[N].avg_rows_sent
    number    平均返回行数。
  full_sql_stat.avg_cost_top_templates.[N].max_rows_sent
    number    最大返回行数。
  full_sql_stat.analyze_success
    boolean    统计分析是否成功。
  full_sql_stat.error_message
    string    错误信息。
  inspection_stat.inspection_score.[N].score
    number    得分。
  inspection_stat.inspection_score.[N].critical
    integer    严重事件。
  inspection_stat.inspection_score.[N].medium
    integer    警告事件。
  inspection_stat.inspection_score.[N].light
    integer    优化事件。
  inspection_stat.inspection_score.[N].cpu_usage
    number    CPU使用率。
  inspection_stat.inspection_score.[N].mem_usage
    number    内存使用率。
  inspection_stat.inspection_score.[N].space_usage
    number    空间使用率。
  inspection_stat.inspection_score.[N].connection_rate
    number    连接使用率。
  inspection_stat.inspection_score.[N].iops_usage
    number    IOPS使用率。
  inspection_stat.inspection_score.[N].thread_running
    number    活跃会话。
  inspection_stat.inspection_score.[N].slow_sql_total
    integer    慢SQL数量。
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].metric
    string    扣分项。
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].lost_points
    number    所扣分数。
  inspection_stat.inspection_score.[N].lost_points_detail_list.[N].risk_level
    string    事件等级。
  inspection_stat.analyze_success
    boolean    统计分析是否成功。
  inspection_stat.error_message
    string    错误信息。
  error_message
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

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
            "reason_content": "存在慢SQL",
            "suggestions": [
              {
                "suggestion_code": "SCALE_UP_INSTANCE",
                "suggestion_content": "升级实例规格"
              }
            ]
          }
        ],
        "risk_code": "SLOW_LOG_ISSUE",
        "risk_content": "慢SQL问题",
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
