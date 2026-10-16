# UpdateP2cVgw

根据P2C VPN网关ID，更新指定的P2C VPN网关

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --p2c_vgw_id
    required    string    path    P2C VPN网关实例ID
  --p2c_vpn_gateway.eip_id
    optional    string    body    eip的ID。用于给P2C VPN网关绑定新的EIP，需要先解绑当前的EIP
  --p2c_vpn_gateway.name
    optional    string    body    P2C VPN网关名称。1-64字符，中文、英文、数字包含下划线
```

## 请求示例

```bash
hcloud VPN UpdateP2cVgw --cli-profile=profileName --project_id=value --p2c_vgw_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  p2c_vpn_gateway
    string    P2C VPN网关对象
  p2c_vpn_gateway.id
    string    P2C VPN网关ID
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "p2c_vpn_gateway": {
    "id": "string"
  },
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
