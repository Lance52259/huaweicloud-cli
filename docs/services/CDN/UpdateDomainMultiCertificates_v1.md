# UpdateDomainMultiCertificates

一个证书配置多个域名，设置域名强制https回源参数。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/config-https-info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --https.access_origin_way
    optional    integer    body    回源方式:1："回源跟随"；2："HTTP"(默认)，3：https（自建）。
  --https.cert_name
    optional    string    body    证书名称（设置证书必填）（长度限制为3-64字符）。
  --https.certificate
    optional    string    body    HTTPS协议使用的SSL证书内容，仅支持PEM编码格式。不启用证书则无需输入。初次配置证书时必传。
  --https.certificate_type
    optional    integer    body    证书类型（0为自有证书 ；1为托管证书，此时不必不传入证书内容和私钥，自动根据证书名称匹配；不传默认为自有证书）
  --https.domain_name
    optional    string    body    域名列表,逗号分割，上限50个域名
  --https.force_redirect_config.redirect_type
    optional    string    body    强制跳转类型。http：强制跳转HTTP。https：强制跳转HTTPS。
  --https.force_redirect_config.switch
    optional    integer    body    强制跳转开关。1打开。0关闭。
  --https.force_redirect_https
    optional    integer    body    强制跳转HTTPS（0：不强制；1：强制） 为空值时默认设置为关闭。（此参数即将下线，建议使用force_redirect_config修改配置）.
  --https.http2
    optional    integer    body    http2.0（0：关闭；1：开启） 为空值时默认设置为关闭
  --https.https_switch
    optional    integer    body    https开关(0："关闭"；1："设置证书")。
  --https.private_key
    optional    string    body    HTTPS协议使用的SSL证书私钥内容，仅支持PEM编码格式。不启用证书则无需输入。初次配置证书时必传。
```

## 请求示例

1. 执行 `hcloud CDN UpdateDomainMultiCertificates/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainMultiCertificates/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "https": {
      "access_origin_way": 1,
      "cert_name": "value",
      "certificate": "value",
      "certificate_type": 1,
      "domain_name": "value",
      "force_redirect_config": {
        "redirect_type": "value",
        "switch": 1
      },
      "force_redirect_https": 1,
      "http2": 1,
      "https_switch": 1,
      "private_key": "value"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud CDN UpdateDomainMultiCertificates/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  https.domain_name
    string    域名列表。
  https.https_switch
    integer    https开关(0："关闭"；1："设置证书")。
  https.access_origin_way
    integer    回源方式:1："回源跟随"；2："HTTP"(默认)，3：https（自建）。
  https.force_redirect_https
    integer    强制跳转HTTPS（0：不强制；1：强制） 。
  https.force_redirect_config.switch
    integer    强制跳转开关。1打开。0关闭。
  https.force_redirect_config.redirect_type
    string    强制跳转类型。http：强制跳转HTTP。https：强制跳转HTTPS。
  https.http2
    integer    http2.0（0：关闭；1：开启）。
  https.cert_name
    string    证书名称。
  https.certificate
    string    证书内容。
  https.certificate_type
    integer    证书类型（0为自有证书 ， 1为托管证书）。
  https.expiration_time
    integer    证书过期时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "https": {
    "access_origin_way": 2,
    "cert_name": "cdn_test_cert",
    "certificate": "-----BEGIN CERTIFICATE----------END CERTIFICATE-----",
    "certificate_type": 0,
    "domain_name": "example1.com",
    "expiration_time": 1925791912000,
    "force_redirect_config": {
      "redirect_type": "https",
      "switch": 1
    },
    "force_redirect_https": 1,
    "http2": 0,
    "https_switch": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
