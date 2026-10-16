# ListInstanceConsumerGroups

查询所有消费组。

- 云服务：Kafka（Kafka）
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
    消费组名过滤查询，过滤方式为字段包含过滤。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    当次查询返回的最大消费组ID个数。
    **约束限制**：
    不涉及。
    **取值范围**：
    1~50。
    **默认取值**：
    10。
  --offset
    optional    string    query    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka ListInstanceConsumerGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ListInstanceConsumerGroups --skeleton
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
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud Kafka ListInstanceConsumerGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  groups.[N].createdAt
    integer    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  groups.[N].group_id
    string    **参数解释**：
    消费组ID。
    **取值范围**：
    不涉及。
  groups.[N].state
    string    **参数解释**：
    消费组状态。
    **取值范围**：
    - DEAD：消费组内没有任何成员，且没有任何元数据。
    - EMPTY：消费组内没有任何成员，存在元数据。
    - PREPARING_REBALANCE：准备开启rebalance。
    - COMPLETING_REBALANCE：所有成员加入group。
    - STABLE：消费组内成员可正常消费。
  groups.[N].coordinator_id
    integer    **参数解释**：
    协调器编号。
    **取值范围**：
    不涉及。
  groups.[N].group_desc
    string    **参数解释**：
    消费组的描述信息。
    **取值范围**：
    不涉及。
  groups.[N].lag
    integer    **参数解释**：
    堆积数。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    消费组总数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "coordinator_id": 1,
      "createdAt": 1691401194847,
      "group_desc": null,
      "group_id": "consumer-1",
      "lag": 0,
      "state": "EMPTY"
    },
    {
      "coordinator_id": 2,
      "createdAt": 1691401194960,
      "group_desc": null,
      "group_id": "consumer-2",
      "lag": 0,
      "state": "STABLE"
    },
    {
      "coordinator_id": 3,
      "createdAt": 1691401207309,
      "group_desc": null,
      "group_id": "consumer-3",
      "lag": 0,
      "state": "STABLE"
    }
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
