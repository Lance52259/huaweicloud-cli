# UpdateTopic

修改主题。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --topic
    required    string    path    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --permission
    optional    string    body    **参数解释**：
    权限。
    **约束限制**：
    仅4.8.0实例支持修改该参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].broker
    optional    string    body    **参数解释**：
    Broker名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].read_queue_num
    optional    number    body    **参数解释**：
    读队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].write_queue_num
    optional    number    body    **参数解释**：
    写队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --read_queue_num
    optional    number    body    **参数解释**：
    总读队列个数。
    **约束限制**：
    仅4.8.0实例支持修改该参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic_desc
    optional    string    body    **参数解释**：
    Topic描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --write_queue_num
    optional    number    body    **参数解释**：
    总写队列个数。
    **约束限制**：
    仅4.8.0实例支持修改该参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RocketMQ UpdateTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ UpdateTopic --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "permission": "value",
    "queues": [
      {
        "broker": "value",
        "read_queue_num": 1,
        "write_queue_num": 1
      }
    ],
    "read_queue_num": 1,
    "topic_desc": "value",
    "write_queue_num": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "topic": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RocketMQ UpdateTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
