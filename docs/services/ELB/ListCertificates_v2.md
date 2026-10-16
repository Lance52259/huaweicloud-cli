# ListCertificates

查询SSL证书。支持过滤查询和分页查询。

- 云服务：ELB（ELB）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elb/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --certificate
    optional    string    query    PEM格式的服务端公有密钥或者用于认证客户端证书的CA证书，由type字段区分。
  --description
    optional    string    query    证书描述SSL证书描述。
  --domain
    optional    string    query    服务端证书所签的域名。
    取值：总长度为0-1024。
    
    普通域名由若干字符串组成，字符串间以"."分割，单个字符串长度不超过63个字符，只能包含英文字母、数字或"-"，且必须以字母或数字开头和结尾。
    
    泛域名仅允许首段为"*"，其他取值限制与普通域名一致。如：*.domain.com，但不能是：*my.domain.com
    
    
    该字段仅type为server时有效。
  --id
    optional    string    query    SSL证书ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：0~intmax。
  --marker
    optional    string    query    分页查询起始的证书id，为空时为查询第一页。
    仅当和limit一起使用时生效
  --name
    optional    string    query    SSL证书的名称。
  --page_reverse
    optional    string    query    分页的顺序，true表示从后往前分页，false表示从前往后分页，默认为false。
    仅当和limit一起使用时生效。
  --private_key
    optional    string    query    PEM格式的服务端私有密钥。
  --protection_reason
    optional    string    query    参数解释： 设置修改保护的原因 
    约束限制： 仅当protection_status为consoleProtection时有效 
    取值范围： 无 
    默认取值： 空
  --protection_status
    optional    string    query    参数解释： 修改保护状态 
    约束限制： 无 
    取值范围： 
    - nonProtection: 不保护 
    - consoleProtection: 控制台修改保护 
    默认取值： nonProtection
  --source
    optional    string    query    参数解释： 证书来源 
    约束限制： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”。 
    取值范围： 无 
    默认取值： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”； 其他情况下默认为空。
  --type
    optional    string    query    SSL证书的类型。默认值：server；取值范围：server：服务端证书；client：客户端证书；
```

## 请求示例

1. 执行 `hcloud ELB ListCertificates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListCertificates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "certificate": "value",
    "description": "value",
    "domain": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": "value",
    "private_key": "value",
    "protection_reason": "value",
    "protection_status": "value",
    "source": "value",
    "type": "value"
  }
}
```

```bash
hcloud ELB ListCertificates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  certificates.[N].id
    string    SSL证书id
  certificates.[N].tenant_id
    string    SSL证书所在的项目ID
  certificates.[N].admin_state_up
    boolean    SSL证书的管理状态；暂不支持
  certificates.[N].name
    string    SSL证书的名称。
  certificates.[N].description
    string    SSL证书的描述。
  certificates.[N].type
    string    SSL证书的类型。分为服务器证书(server)和CA证书(client)。
  certificates.[N].domain
    string    服务器证书所签域名。该字段仅type为server时有效。
  certificates.[N].private_key
    string    服务器证书的私钥。仅type为server时有效。type为server时必选。
  certificates.[N].certificate
    string    当type为server时，表示服务器证书的公钥；当type为client时，表示用于认证客户端证书的CA证书。
  certificates.[N].expire_time
    string    SSL证书的过期时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  certificates.[N].create_time
    string    SSL证书的创建时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  certificates.[N].update_time
    string    SSL证书的更新时间。
    UTC时间，格式为：yyyy-MM-dd HH:mm:ss ，如2020-05-28 08:30:09
  certificates.[N].source
    string    参数解释： 证书来源 
    约束限制： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”。 
    取值范围： 无 
    默认取值： 当scm_certificate_id不为空，且未传入source时，默认取值为“scm”； 其他情况下默认为空。
  certificates.[N].protection_status
    string    参数解释： 修改保护状态 
    约束限制： 无 
    取值范围： 
    - nonProtection: 不保护 
    - consoleProtection: 控制台修改保护 
    默认取值： nonProtection
  certificates.[N].protection_reason
    string    参数解释： 设置修改保护的原因 约束限制： 仅当protection_status为consoleProtection时有效 取值范围： 无 默认取值： 空
  instance_num
    integer    证书的个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
    {
      "certificate": "MIICwjCCAaoCAQAwTzELMAkGA1UEBhMCY24xCzAJBgNVBAgMAmdkMQswCQYDVQQH\n\nDAJ6czELMAkGA1UECgwCaHcxCzAJBgNVBAsMAnpyMQwwCgYDVQQDDANlbGIwggEi\n\nMA0GCSqGSIb3DQEBAQUAA4IBDwAwggEKAoIBAQC4QP+k8uSHLy0GdfvtoExR3U5/\n\n/TcvwQx26/Yno+//UuEak/D/nbpyji2z3WuicerDxQW8YE05uRKHJf8zCLyrIyZN\n\nMM2AfD8ItFiad5U+gNEwTC3xZu3v0gxfLRDtLrDeECcwbE4vSDt+UEJimg7inu35\n\n9ATGaFVqFVCmh+0Uqi6HDXuvVyb2sWygOqg+OFp1P2MuLvirbp0ItmYSA48Kc0Bx\n\ncH2TEPrkk7NodETvoTAPJfvZYrzDMAi2fybZH++bsoxyG1e+Q18i3dQdrZo0bohC\n\n4aB/3znaK701yElP1vngvn4enGXXcZnpaZVIlbBoF1myPBj3U7LkvZb97JJhAgMB\n\nAAGgLjAVBgkqhkiG9w0BCQIxCAwGaHVhd2VpMBUGCSqGSIb3DQEJBzEIDAZodWF3\n\nZWkwDQYJKoZIhvcNAQELBQADggEBADUqR2rPc/TpjZ34G7QSPWDM7SWCbu3iSwsp\n\nFu45+E6qaLXESIEHtJZg9EHzyAP7QCzK7at/QK5RsAdhj9lc8MDfW3AbGEwKNK5d\n\nl6WDN7A3nI7HGcW0nKgGcW4fEo6Gyljxo8eUsR82HGo64pfWHbnjZYIRt06FF2pC\n\nOqJV6aM84og8bheIweuP6KB2Vjc6WvAQxCOfesYhBYXv8PYrqTSVHk0Cb/Yu0q3B\n\naOfl2pAZHc6JkvKSWZ7QigW7WO2CVrXEcn6Nf1Gn6pjxEti6TVyuvUi2DJ9Gb8U3\n\nWF6hEFN4xaagLHcc5XhIVXK/xheT48G+Oh2BfUwy7mWwKbqrrN0=",
      "create_time": "2017-02-25 09:35:27",
      "description": "description for certificate",
      "domain": "www.elb.com",
      "id": "23ef9aad4ecb463580476d324a6c71af",
      "name": "https_certificate",
      "private_key": "-----BEGIN RSA PRIVATE KEY----- Proc-Type: 4,ENCRYPTED DEK-Info: AES-256-CBC,****** -----END RSA PRIVATE KEY-----",
      "type": "server",
      "update_time": "2017-02-25 09:35:27"
    }
  ],
  "instance_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
