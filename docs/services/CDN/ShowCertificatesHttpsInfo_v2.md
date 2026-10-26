# ShowCertificatesHttpsInfo

查询所有绑定HTTPS证书的域名信息

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/domains/https-certificate-info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    optional    string    query    加速域名。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --page_number
    optional    integer    query    查询的页码。取值范围1-65535，不设值时默认值为1。
  --page_size
    optional    integer    query    每页的数量，取值范围1-10000，不设值时默认值为30。
  --user_domain_id
    optional    string    query    域名所属用户的domain_id。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowCertificatesHttpsInfo/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowCertificatesHttpsInfo/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "user_domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowCertificatesHttpsInfo/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "https": [
    {
      "cert_name": "cdn_test",
      "certificate": "-----BEGIN CERTIFICATE-----XX-----END CERTIFICATE-----",
      "certificate_type": 0,
      "domain_id": "3e****************************63",
      "domain_name": "www.example.com",
      "expiration_time": 1606187416000,
      "force_redirect_config": {
        "redirect_type": "http",
        "switch": 1
      },
      "force_redirect_https": 2,
      "http2": 0,
      "https_status": 1,
      "private_key": null
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
