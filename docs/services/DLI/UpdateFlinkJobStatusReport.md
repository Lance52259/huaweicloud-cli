# UpdateFlinkJobStatusReport

该API用于处理边缘Flink作业状态上报信息

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/edgesrv/job-report`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --jobs.[N].create_time
    required    integer    body    时间戳
  --jobs.[N].status
    required    string    body    作业状态
  --message_id
    required    string    body    消息id
  --jobs.[N].exceptions
    optional    string    body    作业异常信息
  --jobs.[N].job_id
    optional    integer    body    作业ID
  --jobs.[N].metrics
    optional    string    body    作业指标信息
  --jobs.[N].plan
    optional    string    body    作业执行计划
  --msg_confirm_topic
    optional    string    body    消息确认topic
```

## 请求示例

1. 执行 `hcloud DLI UpdateFlinkJobStatusReport --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateFlinkJobStatusReport --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "create_time": 1,
        "exceptions": "value",
        "job_id": 1,
        "metrics": "value",
        "plan": "value",
        "status": "value"
      }
    ],
    "message_id": "value",
    "msg_confirm_topic": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI UpdateFlinkJobStatusReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "IEF Flink作业状态信息上报成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.28206",
  "error_msg": "IEF Flink作业状态信息上报失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
