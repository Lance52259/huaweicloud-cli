# UpdateDomainMultiCertificates

一个证书配置多个域名，设置域名强制https回源参数。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/domains/config-https-info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --https.access_origin_way
    optional    integer    body    **参数解释：**
    回源协议
    **约束限制：**
    不涉及
    **取值范围：**
    - 1: 协议跟随
    - 2: http协议
    - 3: https协议
    
    **默认取值：**
    2: http协议
  --https.cert_name
    optional    string    body    **参数解释：**
    证书名称
    **约束限制：**
    https_switch为1时，该参数必填
    **取值范围：**
    3-64个字符，由英文字母、数字及“-”、“_”、空格组成
    **默认取值：**
    不涉及
  --https.certificate
    optional    string    body    **参数解释：**
    SSL证书内容
    **约束限制：**
    - 仅支持PEM编码格式
    - 不启用证书则无需输入
    - 初次配置证书时必传
    - 需要传入完整证书链
    
    **取值范围：**
    证书链长度不超过20KB
    **默认取值：**
    不涉及
  --https.certificate_type
    optional    integer    body    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 自有证书
    - 2: SCM证书
    
    **默认取值：**
    0: 自有证书
  --https.certificates.[N].cert_name
    optional    string    body    **参数解释：**
    证书名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 3-64个字符
    - 由英文字母、数字及“-”、“_”、空格组成
    
    **默认取值：**
    不涉及
  --https.certificates.[N].certificate
    optional    string    body    **参数解释：**
    SSL证书内容
    **约束限制：**
    - 仅支持PEM编码格式
    - 需要传入完整证书链
    
    **取值范围：**
    证书链长度不超过20KB
    **默认取值：**
    不涉及
  --https.certificates.[N].certificate_category
    optional    integer    body    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 国际证书
    - 1: 国密证书
    
    **默认取值：**
    不涉及
  --https.certificates.[N].certificate_type
    optional    integer    body    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 自有证书
    - 1: 云托管证书
    - 2: SCM证书
    
    **默认取值：**
    不涉及
  --https.certificates.[N].enc_certificate
    optional    string    body    **参数解释：**
    国密证书加密证书内容
    **约束限制：**
    certificate_category 为 1 且 certificate_type 为 0 时必传，须与 enc_private_key 同时传入
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.certificates.[N].enc_private_key
    optional    string    body    **参数解释：**
    国密证书加密私钥内容
    **约束限制：**
    certificate_category 为 1 且 certificate_type 为 0 时必传，须与 enc_certificate 同时传入
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.certificates.[N].private_key
    optional    string    body    **参数解释：**
    SSL证书私钥内容
    **约束限制：**
    - 仅支持PEM编码格式
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.certificates.[N].scm_certificate_id
    optional    string    body    **参数解释：**
    SCM证书ID，配置SCM证书时必传
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.domain_name
    optional    string    body    **参数解释：**
    需要配置HTTPS证书的域名
    **约束限制：**
    - 域名间以“,”分隔
    - 最多配置50个域名
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.force_redirect_config.redirect_type
    optional    string    body    强制跳转类型。http：强制跳转HTTP。https：强制跳转HTTPS。
  --https.force_redirect_config.switch
    optional    integer    body    强制跳转开关。1打开。0关闭。
  --https.force_redirect_https
    optional    integer    body    **参数解释：**
    是否开启HTTPS强制跳转，强制客户端使用HTTPS协议访问CDN节点
    > 此参数即将下线，建议使用force_redirect_config修改配置
    
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 关闭
    - 1: 开启
    
    **默认取值：**
    0: 关闭
  --https.http2
    optional    integer    body    **参数解释：**
    HTTP/2开关，支持客户端采用HTTP/2协议访问CDN节点
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 关闭
    - 1: 开启
    
    **默认取值：**
    0: 关闭
  --https.https_switch
    optional    integer    body    **参数解释：**
    证书配置开关
    **约束限制：**
    https_switch为1时，证书参数不能为空
    **取值范围：**
    - 0: 关闭
    - 1: 开启
    
    **默认取值：**
    不涉及
  --https.private_key
    optional    string    body    **参数解释：**
    SSL证书私钥内容
    **约束限制：**
    - 仅支持PEM编码格式
    - 不启用证书则无需输入
    - 初次配置证书时必传
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --https.scm_certificate_id
    optional    string    body    **参数解释：**
    SCM证书ID，可使用云证书与管理服务（CCM）的查询证书列表接口获取
    **约束限制：**
    配置SCM证书时必传
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateDomainMultiCertificates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateDomainMultiCertificates/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "https": {
      "access_origin_way": 0,
      "cert_name": "string",
      "certificate": "string",
      "certificate_type": 0,
      "certificates": [
        {
          "cert_name": "string",
          "certificate": "string",
          "certificate_category": 0,
          "certificate_type": 0,
          "enc_certificate": "string",
          "enc_private_key": "string",
          "private_key": "string",
          "scm_certificate_id": "string"
        }
      ],
      "domain_name": "string",
      "force_redirect_config": {
        "redirect_type": "string",
        "switch": 0
      },
      "force_redirect_https": 0,
      "http2": 0,
      "https_switch": 0,
      "private_key": "string",
      "scm_certificate_id": "string"
    }
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN UpdateDomainMultiCertificates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  https.domain_name
    string    **参数解释：**
    域名列表
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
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
    integer    http2.0（0：关闭；1：开启）
  https.cert_name
    string    **参数解释：**
    证书名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  https.certificate
    string    **参数解释：**
    证书内容
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  https.certificate_type
    integer    证书类型。取值意义：
    - 0：自有证书
    - 2：SCM证书
  https.expiration_time
    integer    **参数解释：**
    证书最近过期时间，Unix时间戳格式，单位为毫秒
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  https.certificate_category
    integer    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 国际证书
    - 1: 国密证书
    
    **默认取值：**
    不涉及
  https.certificates.[N].cert_name
    string    **参数解释：**
    证书名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 3-64个字符
    - 由英文字母、数字及“-”、“_”、空格组成
    
    **默认取值：**
    不涉及
  https.certificates.[N].certificate_category
    integer    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 国际证书
    - 1: 国密证书
    
    **默认取值：**
    不涉及
  https.certificates.[N].certificate_type
    integer    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0: 自有证书
    - 1: 云托管证书
    - 2: SCM证书
    
    **默认取值：**
    不涉及
  https.certificates.[N].certificate
    string    **参数解释：**
    SSL证书内容
    **约束限制：**
    - 仅支持PEM编码格式
    - 需要传入完整证书链
    
    **取值范围：**
    证书链长度不超过20KB
    **默认取值：**
    不涉及
  https.certificates.[N].private_key
    string    **参数解释：**
    SSL证书私钥内容
    **约束限制：**
    - 仅支持PEM编码格式
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  https.certificates.[N].enc_certificate
    string    **参数解释：**
    国密证书加密证书内容
    **约束限制：**
    certificate_category 为 1 且 certificate_type 为 0 时必传，须与 enc_private_key 同时传入
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  https.certificates.[N].enc_private_key
    string    **参数解释：**
    国密证书加密私钥内容
    **约束限制：**
    certificate_category 为 1 且 certificate_type 为 0 时必传，须与 enc_certificate 同时传入
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  https.certificates.[N].scm_certificate_id
    string    **参数解释：**
    SCM证书ID，配置SCM证书时必传
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
    string    执行结果，success，fail
  result.[N].domain_name
    string    域名名称
  result.[N].status
    string    执行结果，success，fail
  result.[N].reason
    string    失败原因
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
  },
  "result": [
    {
      "domain_name": "example1.com",
      "status": "success"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
