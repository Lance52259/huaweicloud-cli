# ShowOneTopic

查询单个主题。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/topics/{{topic}}`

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
```

## 请求示例

```bash
hcloud RocketMQ ShowOneTopic --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  total_read_queue_num
    number    **参数解释**：
    总读队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  total_write_queue_num
    number    **参数解释**：
    总写队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  permission
    string    **参数解释**：
    权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    - sub：拥有订阅权限。
    - pub：拥有发布权限。
    - all：拥有发布、订阅权限。      
    **默认取值**：
    不涉及。
  created_at
    integer    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].broker_name
    string    **参数解释**：
    代理名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].read_queue_num
    number    **参数解释**：
    读队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  brokers.[N].write_queue_num
    number    **参数解释**：
    写队列个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  message_type
    string    **参数解释**：
    消息类型（RocketMQ实例5.x版本才包含此参数）。
    **约束限制**：
    不涉及。
    **取值范围**：
    - NORMAL：普通消息。
    - FIFO：顺序消息。
    - DELAY：定时消息。
    - TRANSACTION：事务消息。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "brokers": [
    {
      "broker_name": "broker-0",
      "read_queue_num": 3,
      "write_queue_num": 3
    }
  ],
  "created_at": 1782377619691,
  "message_type": "NORMAL",
  "name": "topic",
  "permission": "all",
  "total_read_queue_num": 3,
  "total_write_queue_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
