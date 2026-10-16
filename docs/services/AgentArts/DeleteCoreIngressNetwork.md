# DeleteCoreIngressNetwork

该接口用于根据网关ID以及入站网络ID异步删除某一个具体的Agent网关入站网络。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/core/ingresses/{{ingress_id}}/vpc-networks/{{vpc_ingress_network_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ingress_id
    required    string    path    Ingress ID，用于唯一标识一个Ingress实例。
  --vpc_ingress_network_id
    required    string    path    **参数解释**：
    入站网络ID，用于唯一标识一个VPC入站网络实例。
    **取值范围**：
    匹配标准的UUID格式。
```

## 请求示例

```bash
hcloud AgentArts DeleteCoreIngressNetwork --cli-profile=profileName --ingress_id=value --vpc_ingress_network_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    **参数解释**:
    入站网络ID。
  status
    string    **参数解释**:
    入站网络状态。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "fbc36427-d262-454c-9f49-fbc83823e85f",
  "status": "DELETING"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.03000404",
  "error_msg": "资源不存在：runtime_id为xxx的资源未找到"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.03000409",
  "error_msg": "资源冲突：已存在同名资源"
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
