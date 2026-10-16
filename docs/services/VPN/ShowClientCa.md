# ShowClientCa

查询客户端CA证书

- 云服务：VPN（VPN）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-ca-certificates/{{client_ca_certificate_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --client_ca_certificate_id
    required    string    path    客户端 CA 证书 ID
  --vpn_server_id
    required    string    path    VPN服务端 ID
```

## 请求示例

```bash
hcloud VPN ShowClientCa --cli-profile=profileName --project_id=value --client_ca_certificate_id=value --vpn_server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  client_ca_certificate
    string    客户端CA证书
  client_ca_certificate.created_at
    string    创建时间
  client_ca_certificate.expiration_time
    string    过期时间
  client_ca_certificate.id
    string    ID
  client_ca_certificate.issuer
    string    颁发者
  client_ca_certificate.name
    string    证书名
  client_ca_certificate.serial_number
    string    序列号
  client_ca_certificate.signature_algorithm
    string    客户端 CA 证书签名算法
  client_ca_certificate.subject
    string    主体
  client_ca_certificate.updated_at
    string    更新时间
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_ca_certificate": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "expiration_time": "2023-02-08T02:39:50.032Z",
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "issuer": "xxxxx",
    "name": "client_ca_8sux3d",
    "serial_number": "5316xxxxxxxxxxxxx6819",
    "signature_algorithm": "SHA256",
    "subject": "C = CN, O = Huawei, CN = XXX",
    "updated_at": "2023-02-08T02:39:50.032Z"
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
