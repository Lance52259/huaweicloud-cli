# ValidateConsumedMessage

消费验证。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/messages/resend`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    path    **参数解释**：
    消息引擎。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    reliability。
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --client_id
    required    string    body    **参数解释**：
    客户端ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  --group
    required    string    body    **参数解释**：
    Group ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  --msg_id_list.[N]
    optional    array<string>    body    **参数解释**：
    消息列表。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  --topic
    optional    string    body    **参数解释**：
    消息所属Topic。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RocketMQ ValidateConsumedMessage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ ValidateConsumedMessage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "client_id": "string",
    "group": "string",
    "msg_id_list": [
      {}
    ],
    "topic": "string"
  },
  "path": {
    "engine": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RocketMQ ValidateConsumedMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resend_results.[N].msg_id
    string    **参数解释**：
    消息ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  resend_results.[N].error_code
    string    **参数解释**：
    错误码。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
  resend_results.[N].error_message
    string    **参数解释**：
    错误信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resend_results": [
    {
      "error_code": "DMS.00000000",
      "error_message": "Success.",
      "msg_id": "C0A8149E0000277600000000000B6835"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
