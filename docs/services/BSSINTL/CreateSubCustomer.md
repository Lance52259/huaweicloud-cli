# CreateSubCustomer

功能描述：在伙伴销售平台创建客户时同步创建华为云账号，并将客户在伙伴销售平台上的账号与华为云账号进行映射。同时，创建的华为云账号与伙伴账号关联绑定。华为云伙伴能力中心（一级经销商）可以注册云经销商伙伴（二级经销商）的子客户。注册完成后，子客户可以自动和云经销商伙伴绑定。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_area
    required    string    body    客户所属国家地区的两位字母编号。该字母编号遵循ISO 3166标准。 例如：墨西哥 MX
  --xaccount_id
    required    string    body    伙伴销售平台的用户唯一标识，该标识的具体值由伙伴分配。
  --xaccount_type
    required    string    body    华为分给合作伙伴的平台标识。 该标识的具体值由华为分配。获取方法请参见[如何获取xaccountType的取值](https://support.huaweicloud.com/intl/zh-cn/api-bpconsole/bpconsole_apifaq_00002.html)。
  --domain_name
    optional    string    body    客户的华为云账号名。 如果为空，随机生成。 不能以“op_”或“shadow_”开头且不能全为数字。 校验长度（5到32位）和规则^\(\[a-zA-Z_-\]\(\[a-zA-Z0-9_-\]\)\*\)$。
  --email
    optional    string    body    邮箱地址。 格式：必须含有@。
  --include_association_result
    optional    boolean    body    是否返回子客户的关联结果。 true：返回子客户和伙伴的关联结果false：不返回子客户和伙伴的关联结果 默认值为false。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见查询云经销商列表。 如果需要创建云经销商的子客户，必须携带该字段。除此之外，此参数不做处理。
  --is_close_market_ms
    optional    string    body    是否关闭营销消息的发送： true：关闭false：不关闭（默认）
  --password
    optional    string    body    密码规则如下： 至少包含以下四种字符中的两种： 大写字母、小写字母、数字、特殊字符；不能和账号名或倒序的账号名相同；不能包含邮箱。 如果为空，用户没有密码，则不能直接在华为云登录，只能通过伙伴系统SSO方式跳转到华为云。
  --verification_code
    optional    string    body    验证码。 请调用“发送验证码”接口获取。 如果邮箱不存在，不需要输入验证码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSSINTL CreateSubCustomer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSSINTL CreateSubCustomer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "domain_area": "HK",
    "domain_name": "test",
    "email": "xxx@huawei.com",
    "include_association_result": true,
    "indirect_partner_id": "a0d736359ada40aab6502d1a828c1809",
    "is_close_market_ms": "true",
    "password": "xxxxxxx",
    "verification_code": "253xxx",
    "xaccount_id": "35reyxxxx",
    "xaccount_type": "xxx_IDP"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSSINTL CreateSubCustomer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    客户ID。 只有成功或者错误码在CBC.99000050时才会返回。
  domain_name
    string    客户的华为云账号名。 若请求参数中传递了此参数值，此处返回的响应值与请求参数中取值一致。若请求参数中未传递此参数值，此处返回的响应值为系统随机生成的32位字符串。 只有成功时或者错误码在CBC.99000050时才会返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "06a7969058802f0c0f01c00b91846780",
  "domain_name": "a0d736359ada40aab6502d1a828c1809"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
