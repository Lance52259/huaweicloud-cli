# SendMessage

发送消息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RocketMQ SendMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ SendMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "body": "string",
    "property_list": [
      {
        "name": "string",
        "value": "string"
      }
    ],
    "topic": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RocketMQ SendMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
