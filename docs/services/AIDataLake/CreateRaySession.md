# CreateRaySession

创建一个交互式会话。本接口为同步接口，用于Notebook等交互式工具连接Ray集群。联邦用户认证场景下，会返回含联邦用户身份对应的凭据名称。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/ray-sessions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：端点名称。
    **约束限制**：遵循RFC 1035规范，字母开头，字母或数字结尾。
    **取值范围**：长度为1~63个字符，包含小写字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：会话名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的中文、字母、数字、中划线、半角句号、空格的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：Job名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的英文字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：0~1024字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0-1024的任意字符组合，不包含“!”、“<”、“>”、“=”、“&”、“"”、“'”。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateRaySession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateRaySession --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": {},
    "endpoint_name": "string",
    "name": {}
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateRaySession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_id
    string    **参数解释**：会话ID。
    **取值范围**：长度为1~36的英文、数字和中划线的组合。
  secret_name
    string    **参数解释**：pod-agency委托Secret名称，用于挂载联邦身份凭证。非AIHub联邦认证场景下返回空字符串。
    **约束限制**：不涉及。
    **取值范围**：长度不超过256个字符，为空时返回空字符串。
    **默认取值**：空字符串。
  ray_grpc_server_port
    string    **参数解释**：Ray集群GRPC连接端口号。
    **约束限制**：不涉及。
    **取值范围**：长度不超过5个字符，为空时返回空字符串。
    **默认取值**：空字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ray_grpc_server_port": "10001",
  "secret_name": "pod_agency_myAgency_001234_20260717120000",
  "session_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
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
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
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

该云服务完整的错误码表见 [errors.md](errors.md)。
