# ShowFlinkMetric

查询Flink作业监控信息, 支持同时查询多个Flink作业的监控信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    required    array<integer>    body    作业ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ShowFlinkMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ShowFlinkMetric --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ShowFlinkMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求是否成功
  message
    string    消息内容。
  metrics.jobs.[N].job_id
    integer    作业ID。
  metrics.jobs.[N].metrics.sinks.[N].corrupted_records
    integer    脏数据记录数。
  metrics.jobs.[N].metrics.sinks.[N].name
    string    输入流或输出流名称。
  metrics.jobs.[N].metrics.sinks.[N].records
    integer    总记录数。
  metrics.jobs.[N].metrics.sources.[N].corrupted_records
    integer    脏数据记录数。
  metrics.jobs.[N].metrics.sources.[N].name
    string    输入流或输出流名称。
  metrics.jobs.[N].metrics.sources.[N].records
    integer    总记录数。
  metrics.jobs.[N].metrics.total_read_rate
    number    总输入速率
  metrics.jobs.[N].metrics.total_write_rate
    number    总输出速率
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "消息内容",
  "metrics": {
    "jobs": [
      {
        "job_id": 0,
        "metrics": {
          "sinks": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "sources": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "total_read_rate": 100,
          "total_write_rate": 100
        }
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.16001",
  "error_msg": "作业id不存在请提供一个可用的jobId, jobId可以从数据湖探索服务的作业列表页获取"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
