# CreateV2NetworkConnection

创建网络连接。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/connections`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --network_id
    required    string    path    **参数解释**：网络ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --dest_subnet_id
    required    string    body    **参数解释**：需要建立连接的subnet id，标准的UUID。
    **约束限制**：必填。
  --dest_vpc_id
    required    string    body    **参数解释**：需要建立连接的vpc id，标准的UUID。
    **约束限制**：必填。
  --name
    required    string    body    **参数解释**：连接名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2NetworkConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2NetworkConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dest_subnet_id": "string",
    "dest_vpc_id": "string",
    "name": "string"
  },
  "path": {
    "network_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2NetworkConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：连接名称。
  id
    string    **参数解释**：连接id。
  dest_vpc_id
    string    **参数解释**：需要建立连接的vpc id。
  dest_subnet_id
    string    **参数解释**：需要建立连接的subnet id。
  status
    string    **参数解释**：网络连接状态。
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "dest_subnet_id": "eea4ea9c-4f63-4d04-bb79-cab69594a0c2",
  "dest_vpc_id": "88aaa53a-bcde-4267-98fd-2359b8370af7",
  "id": "22b76469-08e3-4937-8c1d-7aad34892be1",
  "name": "to-hbase",
  "status": "CREATING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
