# CreateTopicOrBatchDeleteTopic

创建主题或批量删除主题。

- 云服务：RocketMQ（RocketMQ）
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
  --action
    optional    string    query    **参数解释**：
    批量删除Topic时使用，不配置则为创建接口。
    **约束限制**：
    不涉及。
    **取值范围**：
    - delete：批量删除Topic。
    - 不填：创建Topic。
    **默认取值**：
    不涉及。
  --brokers.[N]
    optional    array<string>    body    **参数解释**：
    关联的代理。
    **约束限制**：
    仅RocketMQ实例4.8.0版本需要填写此参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --message_type
    optional    string    body    **参数解释**：
    消息类型。
    **约束限制**：
    仅RocketMQ实例5.x版本需要填写此参数。
    **取值范围**：
    - NORMAL：普通消息。
    - FIFO：顺序消息。
    - DELAY：定时消息。
    - TRANSACTION：事务消息。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    主题名称。
    **约束限制**：
    只能由英文字母、数字、百分号、竖线、中划线、下划线组成，长度3~64个字符。
    当创建主题时必填。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --permission
    optional    string    body    **参数解释**：
    权限。
    **约束限制**：
    仅RocketMQ实例4.8.0版本需要填写此参数。
    **取值范围**：
    - pub：发布。
    - sub：订阅。
    - all：发布+订阅。
    **默认取值**：
    不涉及。
  --queue_num
    optional    number    body    **参数解释**：
    总队列数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    不涉及。
  --queues.[N].broker
    optional    string    body    **参数解释**：
    关联的代理。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --queues.[N].queue_num
    optional    number    body    **参数解释**：
    队列数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    不涉及。
  --topics.[N]
    optional    array<string>    body    **参数解释**：
    主题列表，当批量删除主题时使用。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ CreateTopicOrBatchDeleteTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ CreateTopicOrBatchDeleteTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "brokers": [
      {}
    ],
    "message_type": "value",
    "name": "value",
    "permission": "value",
    "queue_num": 1,
    "queues": [
      {
        "broker": "value",
        "queue_num": 1
      }
    ],
    "topics": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud RocketMQ CreateTopicOrBatchDeleteTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    主题名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  job_id
    string    **参数解释**：
    删除主题任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "topic-test",
  "job_id": "8abfa7b27fd97930017fd99a8aab0165"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
