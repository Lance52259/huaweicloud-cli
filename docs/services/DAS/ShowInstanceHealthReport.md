# ShowInstanceHealthReport

获取实例健康诊断报告内容。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/get-instance-health-report`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --instance_id
    required    string    path    实例ID。
  --task_id
    required    string    query    任务ID。
```

## 请求示例

```bash
hcloud DAS ShowInstanceHealthReport --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    日报诊断是否成功。
  start_at
    integer    日报诊断区间的起始时间（Unix timestamp），单位：毫秒。
  end_at
    integer    日报诊断区间的结束时间（Unix timestamp），单位：毫秒。
  task_id
    string    报告ID。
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
  disk_stat.analyze_success
    boolean    统计分析是否成功。
  disk_stat.error_message
    string    错误信息。
  table_space_stat.size_top.[N].database
    string    数据库名。
  table_space_stat.size_top.[N].table
    string    表名。
  table_space_stat.size_top.[N].db_engine
    string    数据库引擎。
  table_space_stat.size_top.[N].table_size
    integer    表大小。
  table_space_stat.size_top.[N].data_size
    integer    数据大小。
  table_space_stat.size_top.[N].index_size
    integer    索引大小。
  table_space_stat.size_top.[N].rows
    integer    行数量。
  table_space_stat.rows_top.[N].database
    string    数据库名。
  table_space_stat.rows_top.[N].table
    string    表名。
  table_space_stat.rows_top.[N].db_engine
    string    数据库引擎。
  table_space_stat.rows_top.[N].table_size
    integer    表大小。
  table_space_stat.rows_top.[N].data_size
    integer    数据大小。
  table_space_stat.rows_top.[N].index_size
    integer    索引大小。
  table_space_stat.rows_top.[N].rows
    integer    行数量。
  table_space_stat.size_incr_top.[N].database
    string    数据库名。
  table_space_stat.size_incr_top.[N].table
    string    表名。
  table_space_stat.size_incr_top.[N].increment
    integer    增长量。
  table_space_stat.size_incr_top.[N].analyze_success
    boolean    统计分析是否成功。
  table_space_stat.size_incr_top.[N].error_message
    string    错误信息。
  table_space_stat.rows_incr_top.[N].database
    string    数据库名。
  table_space_stat.rows_incr_top.[N].table
    string    表名。
  table_space_stat.rows_incr_top.[N].increment
    integer    增长量。
  table_space_stat.rows_incr_top.[N].analyze_success
    boolean    统计分析是否成功。
  table_space_stat.rows_incr_top.[N].error_message
    string    错误信息。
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
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_stat": {
    "analyze_success": true,
    "peak_stats": [
      {
        "max_value": 4500,
        "metric": "iops",
        "normalized": 0.020422222222222224,
        "stage": "LIGHT",
        "timestamp": 1728750600,
        "value": 91.9
      }
    ],
    "ratio_stats": [
      {
        "critical_ratio": 0,
        "light_ratio": 1,
        "max_value": 4500,
        "medium_ratio": 0,
        "metric": "iops"
      }
    ]
  },
  "full_sql_stat": {
    "analyze_success": true,
    "collect_full_sql": true,
    "execute_top_templates": [
      {
        "avg_query_time": 5,
        "avg_rows_examined": 0,
        "databases": [
          "test_db"
        ],
        "sum_rows_examined": 0,
        "template": "CREATE TABLE IF NOT EXISTS table_001 (id int)",
        "template_id": "B38F825636B24B7",
        "times": 1
      }
    ]
  },
  "inspection_stat": {
    "analyze_success": true,
    "inspection_score": [
      {
        "connection_rate": 0.54,
        "cpu_usage": 3.93,
        "critical": 0,
        "iops_usage": 0.28,
        "light": 0,
        "lost_points_detail_list": [
          {
            "lost_points": 0,
            "metric": "memUsage",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "cpuUsage",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "spaceUsage",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "iopsUsage",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "connectionRate",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "threadRunning",
            "risk_level": "NORMAL"
          },
          {
            "lost_points": 0,
            "metric": "slowSqlTotal",
            "risk_level": "NORMAL"
          }
        ],
        "medium": 0,
        "mem_usage": 22.91,
        "score": 100,
        "slow_sql_total": 0,
        "space_usage": 8.66,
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
    "instance_name": "rds-sql-勿删1",
    "mem": 8,
    "project_id": "052041494800d57c2f02c00275b4c247",
    "tenant_id": "05204146e600d48f0f02c002850ec340"
  },
  "performance_stat": {
    "analyze_success": true,
    "peak_stats": [
      {
        "max_value": 11178,
        "metric": "qps",
        "normalized": 0.005804258364644837,
        "stage": "LIGHT",
        "timestamp": 1728756000,
        "value": 64.88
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
    "rows_examined_exceeding": [],
    "top_execute_slow_logs": [
      {
        "avg_query_time": 0.9021538595657752,
        "avg_rows_examined": 0,
        "avg_rows_sent": 0,
        "databases": [
          "test_db"
        ],
        "max_query_time": 45.08398997783661,
        "sum_rows_examined": 0,
        "template": "INSERT INTO test123 VALUES (?);",
        "template_id": "5B20B6BF446F926F",
        "times": 83
      }
    ]
  },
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
                "suggestion_code": "ANALYZE_SLOW_LOG",
                "suggestion_content": "分析慢SQL查找问题根源"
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
    "analyze_success": true
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
