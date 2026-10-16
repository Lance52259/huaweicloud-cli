# ShowRocketMqConfigs

该接口用于查询RocketMQ配置，若成功则返回配置的相关信息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/configs`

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
    optional    integer    query    **参数解释**：
    查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    integer    query    **参数解释**：
    偏移量，表示从此偏移量开始查询，offset大于等于0。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ ShowRocketMqConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    **参数解释**：
    总数。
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
  rocketmq_configs.[N].name
    string    **参数解释**：
    RocketMQ配置名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  rocketmq_configs.[N].value
    string    **参数解释**：
    RocketMQ配置当前值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  rocketmq_configs.[N].config_type
    string    **参数解释**：
    RocketMQ配置的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - dynamic：动态。
    - static：静态。   
    **默认取值**：
    不涉及。
  rocketmq_configs.[N].default_value
    string    **参数解释**：
    RocketMQ配置的默认值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  rocketmq_configs.[N].valid_values
    string    **参数解释**：
    RocketMQ配置取值的范围。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  rocketmq_configs.[N].value_type
    string    **参数解释**：
    RocketMQ配置值的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - integer：整数类型。
    - boolean：布尔类型。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_offset": -1,
  "previous_offset": -1,
  "rocketmq_configs": [
    {
      "config_type": "dynamic",
      "default_value": "48",
      "name": "fileReservedTime",
      "valid_values": "1~720",
      "value": "48",
      "value_type": "integer"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
