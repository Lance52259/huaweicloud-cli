# ShowAccount

查询有关指定账号的信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：Organizations（Organizations）
- 接口版本：v1
- 请求方式：`GET /v1/organizations/accounts/{{account_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --account_id
    required    string    path    账号的唯一标识符（ID）。
  --with_register_contact_info
    optional    boolean    query    是否返回账号邮箱、手机号信息。若此参数为True，Limit最多200。
```

## 请求示例

```bash
hcloud Organizations ShowAccount --cli-profile=profileName --account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account.id
    string    账号的唯一标识符（ID）。
  account.urn
    string    账号的统一资源名称。
  account.join_method
    string    账号加入组织的方式。invited：邀请加入，created：创建加入。
  account.status
    string    账号当前的状态。active：有效； suspended：已关闭； pending_closure：关闭中。
  account.joined_at
    string    账号加入组织的日期。
  account.name
    string    账号名称
  account.mobile_phone
    string    手机号码
  account.intl_number_prefix
    string    手机号前缀。
  account.email
    string    与此账号关联的电子邮件地址。
  account.description
    string    描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account": {
    "description": "string",
    "email": null,
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "intl_number_prefix": "null,",
    "join_method": "invited",
    "joined_at": "2022-08-24T06:41:15Z",
    "mobile_phone": "null,",
    "name": "paas_iam_573331",
    "status": "active",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
