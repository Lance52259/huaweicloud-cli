# ListCoreIngressNetworks

该接口用于查询某一个具体的Agent网关下的所有入站网络列表，不支持分页。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/ingresses/{{ingress_id}}/vpc-networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ingress_id
    required    string    path    Ingress ID，用于唯一标识一个Ingress实例。
```

## 请求示例

```bash
hcloud AgentArts ListCoreIngressNetworks --cli-profile=profileName --ingress_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    VPC入站网络总数。
  items.[N].id
    string    **参数解释**:
    入站网络ID。
  items.[N].status
    string    **参数解释**:
    入站网络状态。
  items.[N].subnet_id
    string    **参数解释**:
    VPC子网ID。
  items.[N].ip_address
    string    **参数解释**:
    分配的IP地址。
  items.[N].created_at
    string    **参数解释**:
    资源创建时间。
  items.[N].updated_at
    string    **参数解释**:
    资源最后更新时间。
  items.[N].default_private_zone_domain_name
    string    **参数解释**:
    默认私网域名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_at": "2023-01-01T01:01:01Z",
      "default_private_zone_domain_name": "xx.huaweicloud-agentarts.com",
      "id": "fbc36427-d262-454c-9f49-fbc83823e85f",
      "ip_address": "172.16.0.100",
      "status": "ACTIVE",
      "subnet_id": "d3bad420-33b8-4e26-e99b-bdf67aa8e72e",
      "updated_at": "2023-01-02T02:02:02Z"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
