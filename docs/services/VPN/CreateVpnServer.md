# CreateVpnServer

创建一个VPN 服务端

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/vpn-servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --p2c_vgw_id
    required    string    path    P2C VPN网关实例ID
  --vpn_server.client_cidr
    required    string    body    客户端网段
  --vpn_server.local_subnets.[N]
    required    array<string>    body    本端网段列表，至少有一个本端网段
  --vpn_server.client_auth_type
    optional    string    body    客户端认证类型
  --vpn_server.client_ca_certificates.[N].content
    optional    string    body    证书内容
  --vpn_server.client_ca_certificates.[N].name
    optional    string    body    证书名
  --vpn_server.dns_servers.[N]
    optional    array<string>    body    DNS服务器列表，最多两个DNS
  --vpn_server.idp_name
    optional    string    body    身份提供商名称。
  --vpn_server.server_certificate.id
    optional    string    body    服务端证书ID,为CCM服务中的证书ID。服务端证书类型为CCM时，必填
  --vpn_server.server_certificate.source
    optional    string    body    证书来源
  --vpn_server.ssl_options.encryption_algorithm
    optional    string    body    加密算法
  --vpn_server.ssl_options.is_compressed
    optional    boolean    body    是否压缩
  --vpn_server.ssl_options.port
    optional    integer    body    端口
  --vpn_server.ssl_options.protocol
    optional    string    body    协议
  --vpn_server.tunnel_protocol
    optional    string    body    隧道协议类型
```

## 请求示例

1. 执行 `hcloud VPN CreateVpnServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPN CreateVpnServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "vpn_server": {
      "client_auth_type": "value",
      "client_ca_certificates": [
        {
          "content": "value",
          "name": "value"
        }
      ],
      "client_cidr": "value",
      "dns_servers": [
        {}
      ],
      "idp_name": "value",
      "local_subnets": [
        {}
      ],
      "server_certificate": {
        "id": "value",
        "source": "value"
      },
      "ssl_options": {
        "encryption_algorithm": "value",
        "is_compressed": true,
        "port": 1,
        "protocol": "value"
      },
      "tunnel_protocol": "value"
    }
  },
  "path": {
    "p2c_vgw_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VPN CreateVpnServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求id
  vpn_server
    object    VPN服务端
  vpn_server.id
    string    VPN服务端 ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "string",
  "vpn_server": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
  }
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
