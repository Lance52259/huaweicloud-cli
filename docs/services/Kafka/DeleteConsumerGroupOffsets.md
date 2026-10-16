# DeleteConsumerGroupOffsets

删除消费组在指定Topic的消费位点。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/groups/{{group}}/delete-offset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    消费组ID。
  --instance_id
    required    string    path    实例ID。
  --topics.[N]
    optional    array<string>    body    Topic列表
```

## 请求示例

1. 执行 `hcloud Kafka DeleteConsumerGroupOffsets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka DeleteConsumerGroupOffsets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topics": [
      {}
    ]
  },
  "path": {
    "group": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka DeleteConsumerGroupOffsets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].name
    string    Topic名称
  topics.[N].success
    boolean    消费位点删除是否成功
  topics.[N].error_code
    string    错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "error_code": "",
      "name": "topic-1",
      "success": true
    },
    {
      "error_code": "",
      "name": "topic-2",
      "success": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
