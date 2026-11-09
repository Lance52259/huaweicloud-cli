# ShowV2AccessService

查询指定网络配置下的接入服务状态。用户可通过该接口轮询接入服务的创建/删除进度和最终状态。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/networks/{{network_id}}/access-services`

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
hcloud AIDataLake ShowV2AccessService --cli-profile=profileName --network_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：接入服务总数。
  access_services.[N].id
    string    **参数解释**：接入服务记录ID。
  access_services.[N].workspace_id
    string    **参数解释**：工作空间ID。
  access_services.[N].network_id
    string    **参数解释**：资源网络ID（v2_network_info.id）。
  access_services.[N].elb_id
    string    **参数解释**：负载均衡器ID（elb_info.id）。
    **约束限制**：仅status=ENABLED（已开启）时有值。
  access_services.[N].vpceps_id
    string    **参数解释**：终端节点服务ID（vpceps_info.id）。
    **约束限制**：仅status=ENABLED（已开启）时有值。
  access_services.[N].vpceps_service_name
    string    **参数解释**：终端节点服务名称。客户购买终端节点(VPCEP)时使用此名称绑定。
    **约束限制**：仅status=ENABLED（已开启）时有值。
  access_services.[N].status
    string    **参数解释**：接入服务状态。
    **取值范围**：
    - DISABLED：已关闭
    - CREATING：开启中
    - ENABLED：已开启
    - ENABLE_FAILED：开启失败
    - DELETING：关闭中
    - DISABLE_FAILED：关闭失败
  access_services.[N].error_code
    string    **参数解释**：失败时的错误码。仅status=ENABLE_FAILED或DISABLE_FAILED时有值。
  access_services.[N].error_msg
    string    **参数解释**：失败时的错误信息。仅status=ENABLE_FAILED或DISABLE_FAILED时有值。
  access_services.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_services": [
    {
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "elb_id": "5c8e1a2b-3d4f-4a5b-9c0d-1e2f3a4b5c6d",
      "error_code": "string",
      "error_msg": "string",
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "network_id": "9f2a7c4e-1b3d-4e5f-8a9b-0c1d2e3f4a5b",
      "status": "ENABLED",
      "vpceps_id": "7a9b1c2d-3e4f-4a5b-8c9d-0e1f2a3b4c5d",
      "vpceps_service_name": "cn-north-4a.vpceps-xxx",
      "workspace_id": "3e1d6b1a-9c2f-4a5d-8b7e-0f1a2b3c4d5e"
    }
  ],
  "total": 1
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
