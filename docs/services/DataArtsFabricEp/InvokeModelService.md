# InvokeModelService

调用已部署的大模型推理实例，发起推理请求

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/services/instances/{{instance_id}}/invocations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    实例的Id
  --workspace_id
    required    string    path    Workspace的ID
  --frequency_penalty
    optional    number    body    数字介于-2.0和2.0之间。 频率惩罚，控制文本中词汇的重复度，避免生成文本中某些词汇或短语出现过于频繁。正值会根据它们在文本中的现有频率惩罚新令牌，从而降低模型逐字重复同一行的可能性。
  --max_tokens
    optional    integer    body    要在聊天完成中生成的最大token数。
    输入token和生成token的总长度受模型的上下文长度限制。
  --messages.[N].content
    optional    string    body    消息的内容
  --messages.[N].role
    optional    string    body    角色
  --model
    optional    string    body    模型名称
  --n
    optional    integer    body    要为每个输入消息生成多少个聊天完成选项。请注意，您将根据所有选项中生成的token数收取费用。将n保持为1，以最小化成本。
  --presence_penalty
    optional    number    body    数字介于-2.0和2.0之间。存在惩罚，控制文本中话题的重复度，避免在对话或文本中反复讨论相同的主题或观点。正值会根据到目前为止它们是否出现在文本中来惩罚新令牌，从而增加模型谈论新主题的可能性。
  --stream
    optional    boolean    body    是否支持流式返回。如果设置，将发送部分消息增量。token变得可用时，将作为仅数据服务器发送的事件发送。
  --temperature
    optional    number    body    Temperature是用于调整随机程度的数字。介于0和2之间。较高的值（如0.8）将使输出更随机，而较低的值（如0.2）将使输出更集中和确定性。
  --top_p
    optional    number    body    核心采样，用于控制 AI 模型根据累积概率考虑的标记范围。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp InvokeModelService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp InvokeModelService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "frequency_penalty": 0,
    "max_tokens": 0,
    "messages": [
      {
        "content": "hello world.",
        "role": "role"
      }
    ],
    "model": "pangu-13b",
    "n": 0,
    "presence_penalty": 0,
    "stream": true,
    "temperature": 0,
    "top_p": 0
  },
  "path": {
    "instance_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp InvokeModelService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    结果流式返回，参数说明请参考ChatCompletionResponse
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
