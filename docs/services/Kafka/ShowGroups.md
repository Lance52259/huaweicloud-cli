# ShowGroups

查询消费组信息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/management/groups/{{group}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group
    required    string    path    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
```

## 请求示例

```bash
hcloud Kafka ShowGroups --cli-profile=profileName --project_id=value --group=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group.group_id
    string    **参数解释**：
    消费组名称。
    **取值范围**：
    不涉及。
  group.state
    string    **参数解释**：
    消费组状态。
    **取值范围**：
    - Dead：消费组内没有任何成员，且没有任何元数据。
    - Empty：消费组内没有任何成员，存在元数据。
    - PreparingRebalance：准备开启rebalance。
    - CompletingRebalance：所有成员加入group。
    - Stable：消费组内成员可正常消费。
  group.coordinator_id
    integer    **参数解释**：
    协调器编号。
    **取值范围**：
    不涉及。
  group.members.[N].host
    string    **参数解释**：
    消费组consumer地址。
    **取值范围**：
    不涉及。
  group.members.[N].assignment.[N].topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  group.members.[N].assignment.[N].partitions.[N]
    array<integer>    **参数解释**：
    分区。
    **取值范围**：
    不涉及。
  group.members.[N].member_id
    string    **参数解释**：
    消费组consumer的ID。
    **取值范围**：
    不涉及。
  group.members.[N].client_id
    string    **参数解释**：
    客户端ID。
    **取值范围**：
    不涉及。
  group.group_message_offsets.[N].partition
    integer    **参数解释**：
    分区编号。
    **取值范围**：
    不涉及。
  group.group_message_offsets.[N].lag
    integer    **参数解释**：
    剩余可消费消息数，即消息堆积数。
    **取值范围**：
    不涉及。
  group.group_message_offsets.[N].topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  group.group_message_offsets.[N].message_current_offset
    integer    **参数解释**：
    当前消费进度。
    **取值范围**：
    不涉及。
  group.group_message_offsets.[N].message_log_end_offset
    integer    **参数解释**：
    最大消息位置（LEO）。
    **取值范围**：
    不涉及。
  group.assignment_strategy
    string    **参数解释**：
    分区分配策略。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "assignment_strategy": "range",
    "coordinator_id": 2,
    "group_id": "test-consumer-group",
    "group_message_offsets": [],
    "members": [
      {
        "assignment": [],
        "client_id": "",
        "host": "",
        "member_id": ""
      }
    ],
    "state": "STABLE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
