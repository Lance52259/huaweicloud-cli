# CreateInstanceTopic

该接口用于向Kafka实例创建Topic。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --id
    required    string    body    **参数解释**：
    Topic名称。
    **约束限制**：
    长度为3-200，以字母开头且只支持大小写字母、中横线、下划线、点以及数字。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
  --partition
    optional    integer    body    **参数解释**：
    Topic分区数，设置消费的并发数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-200。
    **默认取值**：
    不涉及。
  --replication
    optional    integer    body    **参数解释**：
    副本数，配置数据的可靠性。
    **约束限制**：
    副本数和代理数有关，如果有3个代理，最大副本数是3。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
  --retention_time
    optional    integer    body    **参数解释**：
    消息老化时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    1-720
    **默认取值**：
    72
  --sync_message_flush
    optional    boolean    body    **参数解释**：
    是否使用同步落盘，同步落盘会导致性能降低。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：同步落盘。
    - false：不使用同步落盘。
    **默认取值**：
    false
  --sync_replication
    optional    boolean    body    **参数解释**：
    是否开启同步复制。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启。开启后，客户端生产消息时相应的也要设置acks=-1，否则不生效。
    - false：不开启。
    **默认取值**：
    false。
  --topic_desc
    optional    string    body    **参数解释**：
    Topic描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    0-200个字符。
    **默认取值**：
    不涉及。
  --topic_other_configs.[N].name
    optional    string    body    **参数解释**：
    配置名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
  --topic_other_configs.[N].value
    optional    string    body    **参数解释**：
    配置值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka CreateInstanceTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka CreateInstanceTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": "value",
    "partition": 1,
    "replication": 1,
    "retention_time": 1,
    "sync_message_flush": true,
    "sync_replication": true,
    "topic_desc": "value",
    "topic_other_configs": [
      {
        "name": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka CreateInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "test01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
