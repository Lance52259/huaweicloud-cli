# ListInstanceConsumerGroups

查询消费组列表。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/groups`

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
  --group
    optional    string    query    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    10。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0。
```

## 请求示例

1. 执行 `hcloud RocketMQ ListInstanceConsumerGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ListInstanceConsumerGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "group": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RocketMQ ListInstanceConsumerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    **参数解释**：
    消费组总数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].enabled
    boolean    **参数解释**：
    是否可以消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以消费。
    - false：不可以消费。
    **默认取值**：
    不涉及。
  groups.[N].broadcast
    boolean    **参数解释**：
    是否广播。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以广播。
    - false：不可以广播。
    **默认取值**：
    不涉及。
  groups.[N].brokers.[N]
    array<string>    **参数解释**：
    关联的代理列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].group_desc
    string    **参数解释**：
    消费组描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].retry_max_time
    integer    **参数解释**：
    最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~16。
    **默认取值**：
    不涉及。
  groups.[N].created_at
    integer    **参数解释**：
    创建时间。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].permissions.[N]
    array<string>    **参数解释**：
    权限集。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  groups.[N].consume_orderly
    boolean    **参数解释**：
    是否按顺序消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：按顺序消费。
    - false：不按顺序消费。
    **默认取值**：
    不涉及。
  groups.[N].group_online
    boolean    **参数解释**：
    消费组是否在线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：消费组在线。
    - false：消费组不在线。
    **默认取值**：
    不涉及。
  groups.[N].topic_subscription_count
    integer    **参数解释**：
    Topic订阅数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  max
    integer    **参数解释**：
    最大可创建消费组数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  remaining
    integer    **参数解释**：
    剩余可创建消费组数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  next_offset
    integer    **参数解释**：
    下个分页的offset。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  previous_offset
    integer    **参数解释**：
    上个分页的offset。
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
  "groups": [
    {
      "broadcast": false,
      "brokers": [
        "broker-0"
      ],
      "enabled": true,
      "group_desc": "消费组的描述",
      "group_online": false,
      "name": "group1",
      "retry_max_time": 16,
      "topic_subscription_count": 1
    }
  ],
  "max": 0,
  "next_offset": 0,
  "previous_offset": 0,
  "remaining": 0,
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
