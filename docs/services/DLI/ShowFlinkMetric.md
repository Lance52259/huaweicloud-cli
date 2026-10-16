# ShowFlinkMetric

查询Flink作业监控信息, 支持同时查询多个Flink作业的监控信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    required    array<integer>    body    作业ID列表。
```

## 请求示例

1. 执行 `hcloud DLI ShowFlinkMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ShowFlinkMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud DLI ShowFlinkMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
