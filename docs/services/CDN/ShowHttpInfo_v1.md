# ShowHttpInfo

获取加速域名证书。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/domains/{{domain_id}}/https-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
```

## 请求示例

```bash
hcloud CDN ShowHttpInfo/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  https.https_status
    integer    HTTPS证书是否启用。0：不启用，此时无需填写证书及私钥参数；1：启用HTTPS加速并协议跟随回源；2：启用HTTPS加速并HTTP回源；3：启用HTTPS加速并HTTPS回源，开启时需要传递证书及私钥
  https.cert_name
    string    证书名称。（长度限制为3-32字符）。
  https.certificate
    string    证书内容。
  https.private_key
    string    功能说明： HTTPS协议使用的私钥，不启用证书则无需输入。（为了客户信息安全，接口返回私钥为空）
  https.certificate_type
    integer    证书类型。1：代表华为云托管证书；0：表示自有证书。
  https.force_redirect_https
    integer    客户端请求是否强制重定向。1是，0否。（如果为2，表示强制跳转HTTP）
  https.force_redirect_config.switch
    integer    强制跳转开关。1打开。0关闭。
  https.force_redirect_config.redirect_type
    string    强制跳转类型。http：强制跳转HTTP。https：强制跳转HTTPS。
  https.http2
    integer    是否使用HTTP2.0。（1是，0否。）
  https.expiration_time
    integer    证书过期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "https": {
    "cert_name": "cdn_test_cert",
    "certificate": "-----BEGIN CERTIFICATE----------END CERTIFICATE-----",
    "certificate_type": 0,
    "expiration_time": 1636183290000,
    "force_redirect_https": 1,
    "http2": 0,
    "https_status": 2,
    "private_key": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
