# DeleteKafkaTopicMessages

删除Kafka消息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/topics/{{topic}}/messages/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --topic
    required    string    path    Topic名称。
  --partitions.[N].offset
    optional    integer    body    消费位点
  --partitions.[N].partition
    optional    integer    body    分区
```

## 请求示例

1. 执行 `hcloud Kafka DeleteKafkaTopicMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka DeleteKafkaTopicMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "partitions": [
      {
        "offset": 1,
        "partition": 1
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  }
}
```

```bash
hcloud Kafka DeleteKafkaTopicMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  partitions.[N].partition
    integer    分区
  partitions.[N].result
    string    返回结果
  partitions.[N].error_code
    string    返回错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "partitions": [
    {
      "error_code": null,
      "partition": 0,
      "result": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
