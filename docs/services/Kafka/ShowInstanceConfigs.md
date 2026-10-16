# ShowInstanceConfigs

获取实例配置。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud Kafka ShowInstanceConfigs --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kafka_configs.[N].name
    string    配置名称。
  kafka_configs.[N].valid_values
    string    有效值。
  kafka_configs.[N].default_value
    string    默认值。
  kafka_configs.[N].config_type
    string    **参数解释**：
    配置类型。
    **取值范围**：
    - dynamic：动态。
    - static：静态。
  kafka_configs.[N].value
    string    配置当前值。
  kafka_configs.[N].value_type
    string    **参数解释**：
    值类型。
    **取值范围**：
    - string：字符串类型。
    - integer：整数类型。
    - enum：枚举值类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "kafka_configs": [
    {
      "config_type": "dynamic",
      "default_value": "1",
      "name": "min.insync.replicas",
      "valid_values": "1~3",
      "value": "1",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "10485760",
      "name": "message.max.bytes",
      "valid_values": "0~10485760",
      "value": "10485760",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "true",
      "name": "auto.create.groups.enable",
      "valid_values": "true,false",
      "value": "true",
      "value_type": "enum"
    },
    {
      "config_type": "static",
      "default_value": "600000",
      "name": "connections.max.idle.ms",
      "valid_values": "5000~600000",
      "value": "600000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "72",
      "name": "log.retention.hours",
      "valid_values": "1~168",
      "value": "72",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "1000",
      "name": "max.connections.per.ip",
      "valid_values": "100~20000",
      "value": "1000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "1800000",
      "name": "group.max.session.timeout.ms",
      "valid_values": "6000~1800000",
      "value": "1800000",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "false",
      "name": "unclean.leader.election.enable",
      "valid_values": "true,false",
      "value": "false",
      "value_type": "enum"
    },
    {
      "config_type": "static",
      "default_value": "3",
      "name": "default.replication.factor",
      "valid_values": "1~3",
      "value": "3",
      "value_type": "integer"
    },
    {
      "config_type": "dynamic",
      "default_value": "20160",
      "name": "offsets.retention.minutes",
      "valid_values": "1440~30240",
      "value": "20160",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "3",
      "name": "num.partitions",
      "valid_values": "1~200",
      "value": "3",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "6000",
      "name": "group.min.session.timeout.ms",
      "valid_values": "6000~300000",
      "value": "6000",
      "value_type": "integer"
    },
    {
      "config_type": "static",
      "default_value": "true",
      "name": "allow.everyone.if.no.acl.found",
      "valid_values": "true,false",
      "value": "true",
      "value_type": "enum"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
