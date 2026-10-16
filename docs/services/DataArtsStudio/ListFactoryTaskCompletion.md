# ListFactoryTaskCompletion

查询任务完成情况。包括今天，昨天以及近7天的平均任务完成情况。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/monitor/task-completion-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --type
    optional    string    query    查询任务的类型，默认为all，查询所有任务。
    类型有：Dummy、CDM Job、MRS Hive SQL、MRS Spark SQL、MRS Impala SQL、DLI SQL、DLI Spark、Python、DWS SQL、Shell、MRS ClickHouse、MRS HetuEngine
```

## 请求示例

```bash
hcloud DataArtsStudio ListFactoryTaskCompletion --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  yesterday.[N].record_time
    integer    整时的时间点
  yesterday.[N].task_completion_num
    integer    到当前时间点完成的任务数量
  average.[N].record_time
    integer    整时的时间点
  average.[N].task_completion_num
    integer    到当前时间点完成的任务数量
  today.[N].record_time
    integer    整时的时间点
  today.[N].task_completion_num
    integer    到当前时间点完成的任务数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "average": [
    "string"
  ],
  "today": [
    "string"
  ],
  "yesterday": [
    "string"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.20990",
  "error_msg": "Cannot perform the operation because the release package has been released."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
