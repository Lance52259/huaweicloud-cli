# ShowRealTimeJobDetails

查询实时作业的详细监控信息，包括作业运行状态、引擎版本、追踪URL及各子任务详情。
仅支持一键入湖（OneClickCDC）类型的实时作业。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/real-time-jobs/{{job_name}}`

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
  --job_name
    required    string    path    作业名称。
```

## 请求示例

```bash
hcloud DataArtsStudio ShowRealTimeJobDetails --cli-profile=profileName --project_id=value --workspace=value --job_name=value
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
  job_id
    string    作业ID。
  state
    string    作业状态。
    - EXCEPTION：异常
    - STOPPING：停止中
    - SUBMITTING：提交中
    - RUNNING：运行中
    - STOPPED：已停止
    - SUCCESS：成功
  migration_type
    string    作业迁移类型。
    - INCREMENTAL_DATA：增量数据
    - HISTORY_DATA：历史数据
  startup_timestamp
    string    INCREMENTAL_DATA作业启动的时间位点。
  job_engine_version
    string    运行作业时的引擎版本。
  cluster_engine_version
    string    作业关联资源组的引擎版本。
  cluster_type
    string    资源组类型。
  tracking_url
    string    MRS Flink作业trackingUrl。
  metric_info
    string    作业指标信息。
  task_details.[N].task_id
    string    集成任务ID。
  task_details.[N].task_name
    string    任务名称，长度限制0-57个字符。
  task_details.[N].monitor_report_id
    string    DLF作业ID。
  task_details.[N].task_type
    string    任务类型。
    - FLINK：Flink类型
    - SPARK：Spark类型
    - DRS：DRS类型
  task_details.[N].running_status
    string    作业运行状态。
    - INITIALIZING：初始化中
    - SNAPSHOT：全量阶段
    - BINLOG：增量阶段
  task_details.[N].external_job_id
    string    计算作业ID，DLI/CCE/DRS执行的作业ID。
  task_details.[N].source_type
    string    源端类型。
  task_details.[N].target_type
    string    目的端类型。
  task_details.[N].tracking_url
    string    MRS Flink作业trackingUrl。
  task_details.[N].state
    string    任务状态。
    - EXCEPTION：异常
    - STOPPING：停止中
    - SUBMITTING：提交中
    - RUNNING：运行中
    - STOPPED：已停止
    - SUCCESS：成功
  task_details.[N].error_msg
    string    错误信息。
  task_details.[N].create_time
    integer    任务创建时间，毫秒时间戳。
  task_details.[N].update_time
    integer    任务更新时间，毫秒时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cluster_engine_version": "23.12.0",
  "cluster_type": "MRS",
  "is_success": true,
  "job_engine_version": "23.12.0",
  "job_id": "36da30dc-b1ea-4f9d-96e1-ddfec9098695",
  "message": "",
  "metric_info": "{\"numRecordsIn\":\"1000\",\"numRecordsOut\":\"980\"}",
  "migration_type": "INCREMENTAL_DATA",
  "startup_timestamp": "1701934124000",
  "state": "RUNNING",
  "task_details": [
    {
      "create_time": 1516952770835,
      "error_msg": "",
      "external_job_id": "4ac07bd4-850b-4c91-be30-6659cc71ce66",
      "monitor_report_id": "123456",
      "running_status": "BINLOG",
      "source_type": "mysql",
      "state": "RUNNING",
      "target_type": "kafka",
      "task_id": "36da30dc-b1ea-4f9d-96e1-ddfec9098695",
      "task_name": "DM_36da30dc-b1ea-4f9d-96e1-ddfec9098695",
      "task_type": "FLINK",
      "tracking_url": "https://192.168.0.2/xxxx/application_1",
      "update_time": 1516952770835
    }
  ],
  "tracking_url": "https://192.168.0.2/xxxx/application_1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.30100",
  "error_msg": "Job [my_realtime_job] does not exist."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
