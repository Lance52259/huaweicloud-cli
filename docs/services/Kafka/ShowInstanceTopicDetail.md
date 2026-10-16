# ShowInstanceTopicDetail

查询Kafka实例Topic详细信息。(单个实例调用不要超过1s一次)

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}`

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
    Topic名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowInstanceTopicDetail --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及
  partitions.[N].partition
    integer    **参数解释**：
    分区ID。
    **取值范围**：
    不涉及
  partitions.[N].leader
    integer    **参数解释**：
    leader副本所在节点的id。
    **取值范围**：
    不涉及
  partitions.[N].leo
    integer    **参数解释**：
    分区leader副本的LEO（Log End Offset）。
    **取值范围**：
    不涉及
  partitions.[N].hw
    integer    **参数解释**：
    分区高水位（HW，High Watermark）。
    **取值范围**：
    不涉及
  partitions.[N].lso
    integer    **参数解释**：
    分区leader副本的LSO（Log Start Offset）。
    **取值范围**：
    不涉及
  partitions.[N].last_update_timestamp
    integer    **参数解释**：
    分区上次写入消息的时间。
    
    格式为Unix时间戳。
    
    单位：毫秒。
    **取值范围**：
    不涉及
  partitions.[N].replicas.[N].broker
    integer    **参数解释**：
    副本所在的节点ID。
    **取值范围**：
    不涉及
  partitions.[N].replicas.[N].leader
    boolean    **参数解释**：
    该副本是否为leader。
    **取值范围**：
    - true：该副本是leader。
    - false：该副本不是leader。
  partitions.[N].replicas.[N].in_sync
    boolean    **参数解释**：
    该副本是否在ISR副本中。
    **取值范围**：
    - true：在ISR副本中。
    - false：不在ISR副本中。
  partitions.[N].replicas.[N].size
    integer    **参数解释**：
    该副本当前日志大小。单位：Byte。
    **取值范围**：
    不涉及
  partitions.[N].replicas.[N].lag
    integer    **参数解释**：
    该副本当前落后hw的消息数。
    **取值范围**：
    不涉及
  group_subscribed.[N]
    array<string>    **参数解释**：
    订阅该Topic的消费组名称列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_subscribed": [
    "test-consumer-group"
  ],
  "partitions": [
    {
      "hw": 13598,
      "last_update_timestamp": 1571477180985,
      "leader": 2,
      "leo": 13598,
      "lso": 0,
      "partition": 0,
      "replicas": [
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 123971146
        },
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123971146
        },
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123971146
        }
      ]
    },
    {
      "hw": 13601,
      "last_update_timestamp": 1571477077146,
      "leader": 1,
      "leo": 13601,
      "lso": 0,
      "partition": 2,
      "replicas": [
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 123889531
        },
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123889531
        },
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 123889531
        }
      ]
    },
    {
      "hw": 13599,
      "last_update_timestamp": 1571477172959,
      "leader": 0,
      "leo": 13599,
      "lso": 0,
      "partition": 1,
      "replicas": [
        {
          "broker": 0,
          "in_sync": true,
          "lag": 0,
          "leader": true,
          "size": 127245604
        },
        {
          "broker": 2,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 127245604
        },
        {
          "broker": 1,
          "in_sync": true,
          "lag": 0,
          "leader": false,
          "size": 127245604
        }
      ]
    }
  ],
  "topic": "test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
