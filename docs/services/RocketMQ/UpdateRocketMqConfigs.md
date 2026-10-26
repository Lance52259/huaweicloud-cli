# UpdateRocketMqConfigs

该接口用于修改RocketMQ配置。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --rocketmq_configs.[N].name
    required    string    body    **参数解释**：
    RocketMQ配置名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --rocketmq_configs.[N].value
    required    string    body    **参数解释**：
    RocketMQ配置目标值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud RocketMQ UpdateRocketMqConfigs --cli-profile=profileName --project_id=value --instance_id=value --rocketmq_configs.[N].name=value --rocketmq_configs.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
