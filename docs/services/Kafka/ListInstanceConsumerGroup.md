# ListInstanceConsumerGroup

查询指定消费组。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    引擎。
  --group
    required    string    path    消费组名过滤查询。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud Kafka ListInstanceConsumerGroup --cli-profile=profileName --project_id=value --engine=value --group=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group.state
    string    **参数解释**：
    消费组状态。
    **取值范围**：
    - DEAD：消费组内没有任何成员，且没有任何元数据。
    - EMPTY：消费组内没有任何成员，存在元数据。
    - PREPARING_REBALANCE：准备开启rebalance。
    - COMPLETING_REBALANCE：所有成员加入group。
    - STABLE：消费组内成员可正常消费。
  group.createdAt
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  group.group_id
    string    **参数解释**：
    消费组名称。
    **取值范围**：
    不涉及。
  group.coordinator_id
    integer    **参数解释**：
    协调器编号。
    **取值范围**：
    不涉及。
  group.assignment_strategy
    string    **参数解释**：
    分区分配策略。
    **取值范围**：
    不涉及。
  group.group_desc
    string    **参数解释**：
    消费组描述。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "assignment_strategy": "",
    "coordinator_id": 0,
    "createdAt": 1765333498068,
    "group_desc": "wefewf",
    "group_id": "test-consumer-group",
    "state": "EMPTY"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
