# ListInstanceTopics

该接口用于查询指定Kafka实例的Topic详情。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/topics`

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
  --limit
    optional    string    query    **参数解释**：
    当次查询返回的最大实例个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0，小于等于200。
    **默认取值**：
    50。
  --offset
    optional    string    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ListInstanceTopics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    Topic总数。
    **取值范围**：
    不涉及。
  size
    integer    **参数解释**：
    分页查询的大小。
    **取值范围**：
    不涉及。
  remain_partitions
    integer    **参数解释**：
    剩余分区数。
    **取值范围**：
    不涉及。
  max_partitions
    integer    **参数解释**：
    分区总数。
    **取值范围**：
    不涉及。
  topic_max_partitions
    integer    **参数解释**：
    单个Topic最大占用分区数。
    **取值范围**：
    不涉及。
  topics.[N].policiesOnly
    boolean    **参数解释**：
    是否为默认策略。
    **取值范围**：
    - true：默认策略。
    - false：不是默认策略。
  topics.[N].name
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及
  topics.[N].replication
    integer    **参数解释**：
    副本数，配置数据的可靠性。
    **取值范围**：
    不涉及
  topics.[N].partition
    integer    **参数解释**：
    Topic分区数，设置消费的并发数。
    **取值范围**：
    不涉及
  topics.[N].retention_time
    integer    **参数解释**：
    消息老化时间。
    **取值范围**：
    0-720
  topics.[N].sync_replication
    boolean    **参数解释**：
    是否开启同步复制，默认关闭。
    **取值范围**：
    - true：开启，客户端生产消息时相应的也要设置acks=-1，否则不生效。
    - false：关闭。
  topics.[N].sync_message_flush
    boolean    **参数解释**：
    是否使用同步落盘。默认值为false。同步落盘会导致性能降低。
    **取值范围**：
    - true：同步落盘。
    - false：不同步落盘。
  topics.[N].external_configs
    object    **参数解释**：
    扩展配置。
  topics.[N].topic_type
    integer    **参数解释**：
    Topic类型。
    **取值范围**：
    - 0：普通Topic。
    - 1：系统(内部)Topic。
  topics.[N].topic_other_configs.[N].name
    string    **参数解释**：
    配置名称。
    **取值范围**：
    不涉及
  topics.[N].topic_other_configs.[N].valid_values
    string    **参数解释**：
    配置有效值。
    **取值范围**：
    不涉及
  topics.[N].topic_other_configs.[N].default_value
    string    **参数解释**：
    配置默认值。
    **取值范围**：
    不涉及
  topics.[N].topic_other_configs.[N].config_type
    string    **参数解释**：
    配置类型。
    **取值范围**：
    - dynamic：动态。
    - static：静态。
  topics.[N].topic_other_configs.[N].value
    string    **参数解释**：
    配置值。
    **取值范围**：
    不涉及
  topics.[N].topic_other_configs.[N].value_type
    string    **参数解释**：
    配置值类型。
    **取值范围**：
    - string：字符串类型。
    - integer：整数类型。
    - enum：枚举值类型。
  topics.[N].topic_desc
    string    **参数解释**：
    Topic描述。
    **取值范围**：
    不涉及
  topics.[N].created_at
    integer    **参数解释**：
    Topic创建时间。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "max_partitions": 300,
  "remain_partitions": 294,
  "size": 0,
  "topic_max_partitions": 200,
  "topics": [
    {
      "created_at": 1688112779916,
      "external_configs": {},
      "name": "Topic-test01",
      "partition": 3,
      "policiesOnly": false,
      "replication": 3,
      "retention_time": 72,
      "sync_message_flush": false,
      "sync_replication": false,
      "topic_desc": "This is a test topic",
      "topic_other_configs": [
        {
          "config_type": "dynamic",
          "default_value": "10485760",
          "name": "max.message.bytes",
          "valid_values": "[0...10485760]",
          "value": "10485760",
          "value_type": "integer"
        },
        {
          "config_type": "dynamic",
          "default_value": "LogAppendTime",
          "name": "message.timestamp.type",
          "valid_values": "[CreateTime, LogAppendTime]",
          "value": "LogAppendTime",
          "value_type": "string"
        }
      ],
      "topic_type": 0
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
