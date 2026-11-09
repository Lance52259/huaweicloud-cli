# CreateRoutingFlowControlPolicy

应用服务器可调用此接口在物联网平台创建数据流转流控策略。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/routing-rule/flowcontrol-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --description
    optional    string    body    **参数说明**：用户自定义的数据流转流控策略描述。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --limit
    optional    integer    body    **参数说明**：数据转发流控大小。单位为tps，取值范围为1~1000的整数，默认为1000.
  --policy_name
    optional    string    body    **参数说明**：数据流转流控策略名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --scope
    optional    string    body    **参数说明**：流控策略作用域.
    **取值范围**：
    - USER：租户级流控策略。
    - CHANNEL：转发通道级流控策略。
    - RULE：转发规则级流控策略。
    - ACTION：转发动作级流控策略。
  --scope_value
    optional    string    body    **参数说明**：流控策略作用域附加值。
    scope取值为USER时，可不携带该字段，表示租户级流控。
    scope取值为CHANNEL时，**取值范围**：HTTP_FORWARDING、DIS_FORWARDING、OBS_FORWARDING、AMQP_FORWARDING、DMS_KAFKA_FORWARDING。
    scope取值为RULE时，该字段为对应的ruleId。
    scope取值为ACTION时，该字段为对应的actionId。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTDA CreateRoutingFlowControlPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA CreateRoutingFlowControlPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description",
    "limit": 1000,
    "policy_name": "policyName",
    "scope": "CHANNEL",
    "scope_value": "HTTP_FORWARDING"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTDA CreateRoutingFlowControlPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  policy_id
    string    **参数说明**：数据流转流控策略id，用于唯一标识一个数据流转流控策略，在创建数据流转流控策略时由物联网平台分配获得。
  policy_name
    string    **参数说明**：数据流转流控策略名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  description
    string    **参数说明**：用户自定义的数据流转流控策略描述。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  scope
    string    **参数说明**：流控策略作用域.
    **取值范围**：
    - USER：租户级流控策略。
    - CHANNEL：转发通道级流控策略。
    - RULE：转发规则级流控策略。
    - ACTION：转发动作级流控策略。
  scope_value
    string    **参数说明**：流控策略作用域附加值。
    scope取值为USER时，可不携带该字段，表示租户级流控。
    scope取值为CHANNEL时，**取值范围**：HTTP_FORWARDING、DIS_FORWARDING、OBS_FORWARDING、AMQP_FORWARDING、DMS_KAFKA_FORWARDING。
    scope取值为RULE时，该字段为对应的ruleId。
    scope取值为ACTION时，该字段为对应的actionId。
  limit
    integer    **参数说明**：数据转发流控大小。单位为tps，取值范围为1~1000的整数，默认为1000.
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "description": "description",
  "limit": 10,
  "policy_id": "adadd5cb-6383-4b5b-a65c-f8c92fdf3c34",
  "policy_name": "policyName",
  "scope": "CHANNEL",
  "scope_value": "HTTP_FORWARDING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
