# CreateV2AccessService

启用接入服务。系统将异步创建ELB和终端节点服务(VPCEPS)，创建完成后返回VPCEPS服务名称供客户购买终端节点(VPCEP)。VPCEPS白名单domainId从请求上下文的用户账号自动获取，无需请求体。此接口为异步接口，返回202表示创建中，前端需轮询GET接口获取最终状态。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/access-services`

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
```

## 请求示例

```bash
hcloud AIDataLake CreateV2AccessService --cli-profile=profileName --network_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    **参数解释**：接入服务记录ID。
  status
    integer    **参数解释**：接入服务状态。
    **取值范围**：
    - 0：已关闭（DISABLED）
    - 1：开启中（CREATING）
    - 2：已开启（ENABLED）
    - 3：开启失败（ENABLE_FAILED）
    - 4：关闭中（DELETING）
    - 5：关闭失败（DISABLE_FAILED）
  vpceps_service_name
    string    **参数解释**：终端节点服务名称。客户购买终端节点(VPCEP)时使用此名称绑定。
    **约束限制**：仅status=2（已开启）时有值。
  error_code
    string    **参数解释**：失败时的错误码。仅status=3或5时有值。
  error_msg
    string    **参数解释**：失败时的错误信息。仅status=3或5时有值。
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "error_code": "string",
  "error_msg": "string",
  "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "status": 2,
  "vpceps_service_name": "cn-north-4a.vpceps-xxx"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "solution_msg": "string"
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
