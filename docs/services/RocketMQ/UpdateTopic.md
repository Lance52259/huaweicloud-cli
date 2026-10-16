# UpdateTopic

修改主题。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}`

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

1. 执行 `hcloud RocketMQ UpdateTopic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ UpdateTopic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud RocketMQ UpdateTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
