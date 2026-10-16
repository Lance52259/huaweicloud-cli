# ListVpnServersByProject

查询租户下的所有服务端信息

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vpn-servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页查询时每页返回的记录数量
  --marker
    optional    string    query    上一页最后一条资源记录的创建时间，为空时为查询第一页。使用说明：必须与limit一起使用。
```

## 请求示例

```bash
hcloud VPN ListVpnServersByProject --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为上一次查询响应中最后一个资源的创建时间
  request_id
    string    请求id
  total_count
    integer    总数
  vpn_servers
    array    服务端列表
  vpn_servers.client_auth_type
    string    客户端认证类型
  vpn_servers.client_ca_certificates
    array    客户端CA证书列表
  vpn_servers.client_ca_certificates.created_at
    string    创建时间
  vpn_servers.client_ca_certificates.expiration_time
    string    过期时间
  vpn_servers.client_ca_certificates.id
    string    ID
  vpn_servers.client_ca_certificates.issuer
    string    颁发者
  vpn_servers.client_ca_certificates.name
    string    证书名
  vpn_servers.client_ca_certificates.serial_number
    string    序列号
  vpn_servers.client_ca_certificates.signature_algorithm
    string    客户端 CA 证书签名算法
  vpn_servers.client_ca_certificates.subject
    string    主体
  vpn_servers.client_ca_certificates.updated_at
    string    更新时间
  vpn_servers.client_cidr
    string    客户端网段
  vpn_servers.created_at
    string    创建时间
  vpn_servers.dns_servers
    array    DNS服务器列表
  vpn_servers.id
    string    服务端 ID
  vpn_servers.idp_name
    string    身份提供商名称。
  vpn_servers.local_subnets
    array    本端网段列表
  vpn_servers.p2c_vgw_id
    string    P2C VPN 网关 ID
  vpn_servers.server_certificate
    object    服务端证书
  vpn_servers.server_certificate.expiration_time
    string    过期时间
  vpn_servers.server_certificate.id
    string    证书 ID，CCM 服务中的certificate_id，证书在CCM中被删除后，该ID为空
  vpn_servers.server_certificate.issuer
    string    颁发者
  vpn_servers.server_certificate.name
    string    证书名
  vpn_servers.server_certificate.serial_number
    string    序列号
  vpn_servers.server_certificate.signature_algorithm
    string    证书签名算法
  vpn_servers.server_certificate.source
    string    证书来源
  vpn_servers.server_certificate.subject
    string    主体
  vpn_servers.ssl_options
    object    SSL隧道协议的可选配置项
  vpn_servers.ssl_options.authentication_algorithm
    string    认证算法
  vpn_servers.ssl_options.encryption_algorithm
    string    加密算法
  vpn_servers.ssl_options.is_compressed
    boolean    是否压缩
  vpn_servers.ssl_options.port
    integer    端口
  vpn_servers.ssl_options.protocol
    string    协议
  vpn_servers.status
    string    服务端状态
  vpn_servers.tunnel_protocol
    string    隧道协议类型
  vpn_servers.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0,
  "vpn_servers": [
    {
      "client_auth_type": "string",
      "client_ca_certificates": [
        {
          "created_at": "2023-02-08T02:39:50.032Z",
          "expiration_time": "2023-02-08T02:39:50.032Z",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
          "issuer": "xxxxx",
          "name": "client_ca_8sux3d",
          "serial_number": "5316xxxxxxxxxxxxx6819",
          "signature_algorithm": "SHA256",
          "subject": "C = CN, O = Huawei, CN = XXX",
          "updated_at": "2023-02-08T02:39:50.032Z"
        }
      ],
      "client_cidr": "172.16.0.1/24",
      "created_at": "2023-02-08T02:39:50.032Z",
      "dns_servers": [
        "172.16.1.1",
        "172.16.1.2"
      ],
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "idp_name": "string",
      "local_subnets": [
        "172.16.0.0/24",
        "172.16.1.0/24"
      ],
      "p2c_vgw_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "server_certificate": {
        "expiration_time": "2023-02-08T02:39:50.032Z",
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "issuer": "xxxxx",
        "name": "vgw_server_certificate1",
        "serial_number": "5316xxxxxxxxxxxxx6819",
        "signature_algorithm": "SHA256",
        "source": "SERVICE_SIGN",
        "subject": "C = CN, O = Huawei, CN = XXX"
      },
      "ssl_options": {
        "authentication_algorithm": "SHA256",
        "encryption_algorithm": "AES-128-GCM",
        "is_compressed": false,
        "port": 443,
        "protocol": "UDP"
      },
      "status": "active",
      "tunnel_protocol": "SSL",
      "updated_at": "2023-02-08T02:39:50.032Z"
    }
  ]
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
