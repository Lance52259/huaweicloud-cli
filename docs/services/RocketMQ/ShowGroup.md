# ShowGroup

查询指定消费组详情。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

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
hcloud RocketMQ ShowGroup --cli-profile=profileName --project_id=value --group=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    **参数解释**：
    是否可以消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：可以消费。
    - false：不可以消费。
    **默认取值**：
    不涉及。
  broadcast
    boolean    **参数解释**：
    是否广播。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启广播消费。
    - false：不开启广播消费。
    **默认取值**：
    不涉及。
  brokers.[N]
    array<string>    **参数解释**：
    关联的代理列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  name
    string    **参数解释**：
    消费组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  group_desc
    string    **参数解释**：
    消费组描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
  retry_max_time
    integer    **参数解释**：
    最大重试次数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  permissions.[N]
    array<string>    **参数解释**：
    权限。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  consume_orderly
    boolean    **参数解释**：
    是否顺序消费。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启顺序消费。
    - false：不开启顺序消费。
    **默认取值**：
    不涉及。
  group_online
    boolean    **参数解释**：
    消费组是否在线。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：消费组在线。
    - false：消费组不在线。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "broadcast": true,
  "brokers": [
    "broker-0"
  ],
  "consume_orderly": false,
  "created_at": 1768549443385,
  "enabled": true,
  "group_desc": "group_description",
  "group_online": false,
  "name": "test",
  "permissions": [],
  "retry_max_time": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
