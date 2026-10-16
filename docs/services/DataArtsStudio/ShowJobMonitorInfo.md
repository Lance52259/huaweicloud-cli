# ShowJobMonitorInfo

查询实时处理集成作业的子任务监控指标结果，包括各子任务的吞吐量、延迟等运行指标。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration/tasks/{{task_id}}/monitor`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --task_id
    required    string    path    作业任务ID。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowJobMonitorInfo --cli-profile=profileName --project_id=value --workspace=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  job_monitor_info_list.[N].update_time
    integer    任务更新时间，毫秒时间戳。
  job_monitor_info_list.[N].node_id
    string    作业源信息。
  job_monitor_info_list.[N].consume_position
    string    作业消费位点。
  job_monitor_info_list.[N].origin_position
    string    起始位点。
  job_monitor_info_list.[N].running_status
    string    作业全量增量运行状态。
    - INITIALIZING：初始化
    - BINLOG：增量同步
    - SNAPSHOT：全量同步
  job_monitor_info_list.[N].total_task_props
    object    单节点聚合后的监控指标。
  job_monitor_info_list.[N].task_info.[N].task_id
    string    Flink作业任务ID。
  job_monitor_info_list.[N].task_info.[N].task_props
    object    任务实时监控指标。
  job_monitor_info_list.[N].snapshot_progress.progress
    string    全量同步整体进度。
  job_monitor_info_list.[N].snapshot_progress.database_total
    integer    全量同步的数据库总数，如果是分库分表，则是逻辑库的数量。
  job_monitor_info_list.[N].snapshot_progress.database_processed
    integer    全量同步的数据库已读取数量，如果是分库分表，则是已读取的逻辑库数量。
  job_monitor_info_list.[N].snapshot_progress.schema_total
    integer    全量同步的schema总数，如果是分库分表，则是schema的数量。
  job_monitor_info_list.[N].snapshot_progress.schema_processed
    integer    全量同步的schema已读取数量，如果是分库分表，则是已读取的schema的数量。
  job_monitor_info_list.[N].snapshot_progress.table_total
    integer    全量同步的表总数，如果是分库分表，则是逻辑表的数量。
  job_monitor_info_list.[N].snapshot_progress.table_processed
    integer    全量同步的表已读取数量，如果是分库分表，则是已读取的逻辑表的数量。
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].progress
    string    单表全量同步进度。
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].database
    string    数据库名或者逻辑库名。
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].table
    string    表名或者逻辑表名。
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].records_read
    integer    读取的表的数据条数。
  job_monitor_info_list.[N].snapshot_progress.table_progress.[N].logic_table
    boolean    是否是逻辑表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_monitor_info_list": [
    {
      "consume_position": "0",
      "node_id": "source-01",
      "origin_position": "0",
      "running_status": "BINLOG",
      "snapshot_progress": {
        "database_processed": 0,
        "database_total": 1,
        "progress": "90.00",
        "schema_processed": 0,
        "schema_total": 1,
        "table_processed": 9,
        "table_progress": [
          {
            "database": "db1",
            "logic_table": false,
            "progress": "100.00",
            "records_read": 5000,
            "table": "table1"
          }
        ],
        "table_total": 10
      },
      "task_info": [
        {
          "task_id": "c24292b6-b778-486a-8976-21c4f44f75ef",
          "task_props": {
            "numRecordsIn": 10000,
            "numRecordsOut": 9980
          }
        }
      ],
      "total_task_props": {
        "numRecordsIn": 10000,
        "numRecordsOut": 9980
      },
      "update_time": 1516952770835
    }
  ],
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMR.00002",
  "error_msg": "作业不存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
