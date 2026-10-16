# ListObejectLevelCompareOverview

查询对象对比任务概览。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/object/compare`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ListObejectLevelCompareOverview/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    对比任务创建时间，UTC时间，例如：2024-04-09T07:00:57Z。
  start_time
    string    对比任务开始时间，UTC时间，例如：2024-04-09T07:00:57Z。
  status
    string    对比任务状态。
    取值：
    - RUNNING：运行中。
    - WAITING_FOR_RUNNING：等待启动中。
    - SUCCESSFUL：完成。
    - FAILED：失败。
    - CANCELLED：已取消。
    - TIMEOUT_INTERRUPT：超时中断。
    - FULL_DOING：全量校验中。
    - INCRE_DOING：增量校验中。
  export_status
    string    生成对比结果报告文件的状态：
     - INIT：初始状态。
     - EXPORTING：对比结果导出中。
     - EXPORT_COMPLETE：对比结果导出完成。
     - EXPORT_COMMON_FAILED：对比结果导出失败。
  report_remain_seconds
    integer    对比结果报告文件有效期剩余时间，单位秒，报告未生成时返回-1。
  compare_job_id
    string    对比任务ID。
  error_msg
    string    失败原因。
  compare_result.[N].type
    string    对象类型：
    取值：
    - DB：数据库。
    - TABLE：表。
    - VIEW：视图。
    - EVENT：事件。
    - ROUTINE：存储过程和函数。
    - INDEX：索引。
    - TRIGGER：触发器。
    - SYNONYM：同义词。
    - FUNCTION：函数。
    - PROCEDURE：存储过程。
    - TYPE：自定义类型。
    - RULE：规则。
    - DEFAULT_TYPE：缺省值。
    - PLAN_GUIDE：执行计划。
    - CONSTRAINT：约束。
    - FILE_GROUP：文件组。
    - PARTITION_FUNCTION：分区函数。
    - PARTITION_SCHEME：分区方案。
    - TABLE_COLLATION：表的排序规则。
    - EXTENSIONS：插件。
  compare_result.[N].source_count
    integer    该类型的对象在源库的个数。
  compare_result.[N].target_count
    integer    该类型的对象在目标库的个数。
  compare_result.[N].status
    integer    对比结果，0为不一致，2为一致，3为未完成。
  database_info
    object    灾备数据库信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compare_job_id": "bfcdc4d9-f0ae-4108-be42-6974d60cd1d2",
  "compare_result": [
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "DB"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "INDEX"
    },
    {
      "source_count": 2,
      "status": 2,
      "target_count": 2,
      "type": "TABLE_COLLATION"
    }
  ],
  "create_time": "2024-04-02T06:17:56Z",
  "export_status": "INIT",
  "report_remain_seconds": -1,
  "start_time": "2024-04-02T06:17:49Z",
  "status": "SUCCESSFUL"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
