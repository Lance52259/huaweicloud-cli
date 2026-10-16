# ExportCertificate

导出证书。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/certificates/{{certificate_id}}/export`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --certificate_id
    required    string    path    证书id。
```

## 请求示例

```bash
hcloud SCM ExportCertificate --cli-profile=profileName --certificate_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  entire_certificate
    string    证书及证书链。
  certificate
    string    证书内容，不包含证书链。
  certificate_chain
    string    证书链。
  private_key
    string    证书私钥。
  enc_certificate
    string    国密证书返回，加密证书内容。
  enc_private_key
    string    国密证书返回，加密证书私钥。
    - 自己生成csr的方式：该字段是加密状态，需要解密。
      解密思路如下: 
      1、从数字信封中获取“对称密钥密文”和“加密私钥密文”；
      2、使用签名私钥解密“对称密钥密文”，得到“对称密钥明文”；
      3、使用对称密钥解密“加密私钥密文”，得到“加密私钥明文”。
    - 非自己生成csr的方式：该字段不需要解密。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificate": "-----BEGIN CERTIFICATE-----*******-----END CERTIFICATE-----",
  "certificate_chain": "-----BEGIN CERTIFICATE-----*******-----END CERTIFICATE-----",
  "entire_certificate": "-----BEGIN CERTIFICATE---******----END CERTIFICATE----------BEGIN CERTIFICATE---******----END CERTIFICATE-----",
  "private_key": "-----BEGIN RSA PRIVATE KEY-----******-----END RSA PRIVATE KEY-----"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
