# ListCertificates

查询ELB证书列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/certificates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    **参数解释**：证书的管理状态。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - true：表示证书可用。
    - false：表示证书不可用。
    
    **默认取值**：不涉及
  --common_name
    optional    array<string>    query    **参数解释**：证书的主域名。
    支持多值查询，查询条件格式：common_name=xxx&common_name=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --description
    optional    array<string>    query    **参数解释**：证书的描述。
    支持多值查询，查询条件格式：*description=xxx&description=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --domain
    optional    array<string>    query    **参数解释**：服务器证书所签域名。
    支持多值查询，查询条件格式：domain=xxx&domain=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：
    *enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:certificates:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --fingerprint
    optional    array<string>    query    **参数解释**：证书的指纹。
    支持多值查询，查询条件格式：fingerprint=xxx&fingerprint=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --id
    optional    array<string>    query    **参数解释**：证书ID。
    支持多值查询，查询条件格式：*id=xxx&id=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --name
    optional    array<string>    query    **参数解释**：证书的名称。
    支持多值查询，查询条件格式：*name=xxx&name=xxx*。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
  --protection_reason
    optional    array<string>    query    **参数解释**：设置修改保护的原因。
    支持多值查询，查询条件格式：protection_reason=xxx&protection_reason=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --protection_status
    optional    array<string>    query    **参数解释**：修改保护状态。
    支持多值查询，查询条件格式：protection_status=xxx&protection_status=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - nonProtection: 不保护
    - consoleProtection: 控制台修改保护，即禁止通过控制台修改。
    
    **默认取值**：不涉及
  --scm_certificate_id
    optional    array<string>    query    **参数解释**：云证书与管理服务（CCM）中的证书ID。
    支持多值查询，查询条件格式：scm_certificate_id=xxx&scm_certificate_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --source
    optional    array<string>    query    **参数解释**：证书来源。
    支持多值查询，查询条件格式：source=xxx&source=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - scm：表示关联云证书与管理服务（CCM）中的证书。
    - 空值：表示自有证书。
    
    **默认取值**：不涉及
  --type
    optional    array<string>    query    **参数解释**：证书的类型。
    支持多值查询，查询条件格式：type=xxx&type=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：
    - server：服务器证书。
    - client：CA证书。
    - server_sm：服务器SM双证书。
    
    **默认取值**：不涉及
```

## 请求示例

1. 执行 `hcloud ELB ListCertificates/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListCertificates/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "common_name": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "domain": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fingerprint": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "protection_reason": [
      "value1"
    ],
    "protection_status": [
      "value1"
    ],
    "scm_certificate_id": [
      "value1"
    ],
    "source": [
      "value1"
    ],
    "type": [
      "value1"
    ]
  }
}
```

```bash
hcloud ELB ListCertificates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  certificates.[N].admin_state_up
    boolean    **参数解释**：证书的管理状态。该字段当前无用，设置为true或者false都不影响证书使用。
    
    **取值范围**：
    - true：表示证书可用。
    - false：表示证书不可用。
  certificates.[N].certificate
    string    **参数解释**：证书内容。支持最大11层证书链(含证书和证书链)。
    
    **取值范围**：PEM编码格式，最大长度20000个字符。
  certificates.[N].description
    string    **参数解释**：证书的描述。
    
    **取值范围**：0-255个字符。
  certificates.[N].domain
    string    **参数解释**：服务器证书所签域名。
    
    **取值范围**：总长度为0-10000，由若干普通域名或泛域名组成，域名之间以","分隔，不超过100个域名。
    - 普通域名：由若干字符串组成，字符串间以"."分隔，单个字符串长度不超过63个字符，只能包含英文字母、数字或"-"，且必须以字母或数字开头和结尾。例：www.test.com。
    - 泛域名：在普通域名的基础上仅允许首字母为"\*"。例：\*.test.com。
  certificates.[N].id
    string    **参数解释**：ELB证书管理对象ID。
    
    **取值范围**：由32位数字和小写字母组成。
  certificates.[N].name
    string    **参数解释**：证书的名称。
    
    **取值范围**：0-255个字符。
  certificates.[N].private_key
    string    **参数解释**：服务器证书的私钥。
    
    **取值范围**：PEM编码格式，最大长度8192个字符。
  certificates.[N].type
    string    **参数解释**：证书的类型。
    
    **取值范围**：
    - server：服务器证书。
    - client：CA证书。
    - server_sm：服务器SM双证书。
  certificates.[N].created_at
    string    **参数解释**：创建时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  certificates.[N].updated_at
    string    **参数解释**：更新时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  certificates.[N].expire_time
    string    **参数解释**：证书有效期的截止时间。
    
    **取值范围**：格式：yyyy-MM-dd'T'HH:mm:ss'Z'，UTC时区。
  certificates.[N].project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  certificates.[N].enc_certificate
    string    **参数解释**：服务器SM双证书的证书内容。
    支持最大11层证书链(含证书和证书链)。
    
    **取值范围**：PEM编码格式。最大长度20000字符。
  certificates.[N].enc_private_key
    string    **参数解释**：服务器SM双证书的私钥。
    
    **取值范围**：PEM编码格式，最大长度8192个字符。
  certificates.[N].scm_certificate_id
    string    **参数解释**：云证书与管理服务（CCM）中的证书ID。
    
    **取值范围**：不涉及
  certificates.[N].common_name
    string    **参数解释**：证书绑定的主域名。
    
    **取值范围**：不涉及
  certificates.[N].fingerprint
    string    **参数解释**：证书指纹。
    
    **取值范围**：不涉及
  certificates.[N].subject_alternative_names.[N]
    array<string>    **参数解释**：证书绑定的域名列表。
    
    **取值范围**：不涉及
  certificates.[N].source
    string    **参数解释**：标记当前证书来源。
    
    **取值范围**：
    - scm：表示关联云证书与管理服务（CCM）中的证书。
    - 空值：表示自有证书。
  certificates.[N].protection_status
    string    **参数解释**：修改保护状态。
    
    **取值范围**： 
    - nonProtection: 不保护
    - consoleProtection: 控制台修改保护，即禁止通过控制台修改。
  certificates.[N].protection_reason
    string    **参数解释**：修改保护的原因。
    
    **取值范围**：不涉及
  certificates.[N].enterprise_project_id
    string    **参数解释**：资源所属的企业项目ID。
    
    **取值范围**：
    - "0"：表示资源属于default企业项目。
    - UUID格式的字符串，表示非默认企业项目。
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "certificates": [
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----\nMIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlD\nb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAG\nA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA\n0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5\nU0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh9\n7B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaS\nIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/K\ny09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0Wy\nYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29t\nhwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUA\nA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAn\njiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDa\nezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZ\nwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI\n+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZ\niYsGDVN+9QBd0eYUHce+77s96i3I\n-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2019-04-21T18:59:43Z",
      "description": "description for certificatehhhh",
      "domain": null,
      "enc_certificate": "",
      "enc_private_key": "",
      "enterprise_project_id": "0",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "5494a835d88f40ff940554992f2f04d4",
      "name": "https_certificate",
      "private_key": "-----BEGIN PRIVATE KEY-----\nMIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M\n253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPe\ntB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rM\nMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXt\nCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2Chl\nZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08k\nEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/Hl\nfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQB\nZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKr\nciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9M\nEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7Ale\nkrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CT\nXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kx\nGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dt\nJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLr\niWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZ\nlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBU\nxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB\n1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAd\nXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak\n/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4Vha\nfI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf\n7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9o\njHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIuk\nfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd\n3fy+1rCUwzOp9LSjtJYf4ege\n-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "server",
      "updated_at": "2019-04-21T18:59:43Z"
    },
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----\nMIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlD\nb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAG\nA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA\n0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5\nU0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh9\n7B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaS\nIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/K\ny09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0Wy\nYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29t\nhwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUA\nA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAn\njiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDa\nezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZ\nwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI\n+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZ\niYsGDVN+9QBd0eYUHce+77s96i3I\n-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2018-10-29T20:16:17Z",
      "description": "description for certificatehhhh",
      "domain": "sda.com",
      "enc_certificate": "",
      "enc_private_key": "",
      "enterprise_project_id": "0",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "7875ccb4c6b44cdb90ab2ab89892ab71",
      "name": "https_certificatekkkk",
      "private_key": "-----BEGIN PRIVATE KEY-----\nMIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M\n253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPe\ntB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rM\nMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXt\nCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2Chl\nZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08k\nEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/Hl\nfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQB\nZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKr\nciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9M\nEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7Ale\nkrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CT\nXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kx\nGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dt\nJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLr\niWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZ\nlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBU\nxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB\n1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAd\nXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak\n/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4Vha\nfI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf\n7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9o\njHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIuk\nfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd\n3fy+1rCUwzOp9LSjtJYf4ege\n-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "client",
      "updated_at": "2019-04-06T21:33:24Z"
    },
    {
      "admin_state_up": true,
      "certificate": "-----BEGIN CERTIFICATE-----\nMIIC4TCCAcmgAwIBAgICEREwDQYJKoZIhvcNAQELBQAwFzEVMBMGA1UEAxMMTXlD\nb21wYW55IENBMB4XDTE4MDcwMjEzMjU0N1oXDTQ1MTExNzEzMjU0N1owFDESMBAG\nA1UEAwwJbG9jYWxob3N0MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA\n0FQGzi3ucTX+DNud1p/b4XVM6I3rY7+Cfge5GMLDIUXIHXCfCgp19Z3807yNpLF5\nU0NqPQZKUrZz3rQeLN9mYiUTJZPutYlFDDbB8CtlgV+eyU9yYJslWx/Bm5kWNPh9\n7B9Yu9pbp2u6zDA99IC4ekKD93KuzxlnLmSle4Y3dbYwk0LpMDL6lfCHKt/W7jaS\nIAzlsxD+QM6l7QjhWJ+kUx+UkboOISjTe7E9XmDLJR7u8LRAQylYKy4zgnv1tn/K\ny09cxLKAFtgoZWQD2FAZJf9F7k1kYNwqITz3CPlLZUUn7yw3nkOOtLMI28IEv0Wy\nYd7CMJQkS1NPJBKNOGfR/wIDAQABozowODAhBgNVHREEGjAYggpkb21haW4uY29t\nhwQKuUvJhwR/AAABMBMGA1UdJQQMMAoGCCsGAQUFBwMBMA0GCSqGSIb3DQEBCwUA\nA4IBAQA8lMQJxaTey7EjXtRLSVlEAMftAQPG6jijNQuvIBQYUDauDT4W2XUZ5wAn\njiOyQ83va672K1G9s8n6xlH+xwwdSNnozaKzC87vwSeZKIOdl9I5I98TGKI6OoDa\nezmzCwQYtHBMVQ4c7Ml8554Ft1mWSt4dMAK2rzNYjvPRLYlzp1HMnI6hkjPk4PCZ\nwKnha0dlScati9CCt3UzXSNJOSLalKdHErH08Iqd+1BchScxCfk0xNITn1HZZGmI\n+vbmunok3A2lucI14rnsrcbkGYqxGikySN6B2cRLBDK4Y3wChiW6NVYtVqcx5/mZ\niYsGDVN+9QBd0eYUHce+77s96i3I\n-----END CERTIFICATE-----",
      "common_name": "www.example.com",
      "created_at": "2019-03-31T22:23:51Z",
      "description": "",
      "domain": "sda.com",
      "enc_certificate": "",
      "enc_private_key": "",
      "enterprise_project_id": "0",
      "expire_time": "2045-11-17T13:25:47Z",
      "fingerprint": "869df7fcb441c2ef3fb9329437815972eeb1ef0e",
      "id": "7f41c96223d34ebaa3c8e836b6625ec0",
      "name": "asdf",
      "private_key": "-----BEGIN PRIVATE KEY-----\nMIIEvgIBADANBgkqhkiG9w0BAQEFAASCBKgwggSkAgEAAoIBAQDQVAbOLe5xNf4M\n253Wn9vhdUzojetjv4J+B7kYwsMhRcgdcJ8KCnX1nfzTvI2ksXlTQ2o9BkpStnPe\ntB4s32ZiJRMlk+61iUUMNsHwK2WBX57JT3JgmyVbH8GbmRY0+H3sH1i72luna7rM\nMD30gLh6QoP3cq7PGWcuZKV7hjd1tjCTQukwMvqV8Icq39buNpIgDOWzEP5AzqXt\nCOFYn6RTH5SRug4hKNN7sT1eYMslHu7wtEBDKVgrLjOCe/W2f8rLT1zEsoAW2Chl\nZAPYUBkl/0XuTWRg3CohPPcI+UtlRSfvLDeeQ460swjbwgS/RbJh3sIwlCRLU08k\nEo04Z9H/AgMBAAECggEAEIeaQqHCWZk/HyYN0Am/GJSGFa2tD60SXY2fUieh8/Hl\nfvCArftGgMaYWPSNCJRMXB7tPwpQu19esjz4Z/cR2Je4fTLPrffGUsHFgZjv5OQB\nZVe4a5Hj1OcgJYhwCqPs2d9i2wToYNBbcfgh8lSETq8YaXngBO6vES9LMhHkNKKr\nciu9YkInNEHu6uRJ5g/eGGX3KQynTvVIhnOVGAJvjTXcoU6fm7gYdHAD6jk9lc9M\nEGpfYI6AdHIwFZcT/RNAxhP82lg2gUJSgAu66FfDjMwQXKbafKdP3zq4Up8a7Ale\nkrguPtfV1vWklg+bUFhgGaiAEYTpAUN9t2DVIiijgQKBgQDnYMMsaF0r557CM1CT\nXUqgCZo8MKeV2jf2drlxRRwRl33SksQbzAQ/qrLdT7GP3sCGqvkxWY2FPdFYf8kx\nGcCeZPcIeZYCQAM41pjtsaM8tVbLWVR8UtGBuQoPSph7JNF3Tm/JH/fbwjpjP7dt\nJ7n8EzkRUNE6aIMHOFEeych/PQKBgQDmf1bMogx63rTcwQ0PEZ9Vt7mTgKYK4aLr\niWgTWHXPZxUQaYhpjXo6+lMI6DpExiDgBAkMzJGIvS7yQiYWU+wthAr9urbWYdGZ\nlS6VjoTkF6r7VZoILXX0fbuXh6lm8K8IQRfBpJff56p9phMwaBpDNDrfpHB5utBU\nxs40yIdp6wKBgQC69Cp/xUwTX7GdxQzEJctYiKnBHKcspAg38zJf3bGSXU/jR4eB\n1lVQhELGI9CbKSdzKM71GyEImix/T7FnJSHIWlho1qVo6AQyduNWnAQD15pr8KAd\nXGXAZZ1FQcb3KYa+2fflERmazdOTwjYZ0tGqZnXkEeMdSLkmqlCRigWhGQKBgDak\n/735uP20KKqhNehZpC2dJei7OiIgRhCS/dKASUXHSW4fptBnUxACYocdDxtY4Vha\nfI7FPMdvGl8ioYbvlHFh+X0Xs9r1S8yeWnHoXMb6eXWmYKMJrAoveLa+2cFm1Agf\n7nLhA4R4lqm9IpV6SKegDUkR4fxp9pPyodZPqBLLAoGBAJkD4wHW54Pwd4Ctfk9o\njHjWB7pQlUYpTZO9dm+4fpCMn9Okf43AE2yAOaAP94GdzdDJkxfciXKcsYr9IIuk\nfaoXgjKR7p1zERiWZuFF63SB4aiyX1H7IX0MwHDZQO38a5gZaOm/BUlGKMWXzuEd\n3fy+1rCUwzOp9LSjtJYf4ege\n-----END PRIVATE KEY-----",
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "scm_certificate_id": "",
      "source": "",
      "subject_alternative_names": [
        "www.example.com"
      ],
      "type": "server",
      "updated_at": "2019-03-31T23:26:49Z"
    }
  ],
  "page_info": {
    "current_count": 3,
    "previous_marker": "5494a835d88f40ff940554992f2f04d4"
  },
  "request_id": "a27e7ae6-d901-4ec2-8e66-b8a1413819ad"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
