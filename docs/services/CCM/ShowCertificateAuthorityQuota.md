# ShowCertificateAuthorityQuota

查询CA证书配额。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/private-certificate-authorities/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCM ShowCertificateAuthorityQuota --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    证书类型:
     - **CERTIFICATE_AUTHORITY**: CA证书；
     - **CERTIFICATE**: 私有证书。
  quotas.resources.[N].used
    integer    已使用配额数。
  quotas.resources.[N].quota
    integer    配额总数：
      - **CERTIFICATE_AUTHORITY**: 当前系统指定100；
      - **CERTIFICATE**: 当前系统指定100000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 100,
        "type": "CERTIFICATE_AUTHORITY",
        "used": 25
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
