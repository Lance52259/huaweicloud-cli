# ShowKafkaScalePreCheckInfo

获取Kafka实例扩容前置检查信息。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/extend-check`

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
```

## 请求示例

```bash
hcloud Kafka ShowKafkaScalePreCheckInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    **参数解释**：
    检查项名称。 
    **取值范围**：
    不涉及。
  [N].success
    boolean    **参数解释**：
    检查项状态。
    **取值范围**：
    - true：正常。
    - false：异常。
  [N].reason
    string    **参数解释**：
    失败原因。   
    **取值范围**：
    不涉及。
  [N].risk
    string    **参数解释**：
    风险等级。  
    **取值范围**：
    - low：低风险。
    - medium：中风险。
    - high：高风险。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "name": "CPU",
    "reason": "",
    "risk": "low",
    "success": true
  },
  {
    "name": "RAM",
    "reason": "",
    "risk": "low",
    "success": true
  },
  {
    "name": "REPLICA",
    "reason": "topic-1-1",
    "risk": "medium",
    "success": false
  },
  {
    "name": "ISR",
    "reason": "",
    "risk": "high",
    "success": true
  },
  {
    "name": "NETWORK",
    "reason": "",
    "risk": "medium",
    "success": true
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
