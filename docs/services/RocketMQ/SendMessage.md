# SendMessage

发送消息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    - rocketmq：RocketMQ消息引擎。
    - reliability：RocketMQ消息引擎别称。
    **默认取值**：
    不涉及。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --body
    required    string    body    **参数解释**：
    消息内容。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic
    required    string    body    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --property_list.[N].name
    optional    string    body    **参数解释**：
    特性名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  --property_list.[N].value
    optional    string    body    **参数解释**：
    特性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ SendMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ SendMessage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "body": "value",
    "property_list": [
      {
        "name": "value",
        "value": "value"
      }
    ],
    "topic": "value"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ SendMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  body
    string    **参数解释**：
    消息内容。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  property_list.[N].name
    string    **参数解释**：
    特性名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  property_list.[N].value
    string    **参数解释**：
    特性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  msg_id
    string    **参数解释**：
    消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  queue_id
    number    **参数解释**：
    队列ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  queue_offset
    number    **参数解释**：
    队列offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  broker_name
    string    **参数解释**：
    Broker名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": "test",
  "broker_name": "broker-0",
  "msg_id": "644F0E2A315323EAB33D8F4733110009",
  "property_list": [],
  "queue_id": 0,
  "queue_offset": 0,
  "topic": "aaaaaaaaaaaa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
