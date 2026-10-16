# CreateSubEnterpriseAccount

企业主账号在自建平台创建企业子账号。

企业主账号创建企业子账号请参见[这里](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0104194162.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/enterprises/multi-accounts/sub-customers`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --new_sub_customer.customer_name
    required    string    body    企业子账号登录名。
  --new_sub_customer.password
    required    string    body    企业子账号的登录密码。
  --party_id
    required    string    body    企业子账号挂载的组织单元。 组织单元的Party ID，通过查询企业组织结构接口的响应获得。
  --sub_customer_association_type
    required    integer    body    子账号关联类型：1：同一法人。 关联类型目前只能是同一法人。
  --display_name
    optional    string    body    企业子账号的显示名称，不限制特殊字符。
  --financial_custody
    optional    integer    body    是否开通财务托管，0：不开通；1：开通。默认值0，默认不开通。
  --new_sub_customer.mobile_phone
    optional    string    body    企业管理员的手机号码。如果use_pri_mobile_phone取值为Y，则这个参数无效，否则必选。
  --new_sub_customer.use_pri_mobile_phone
    optional    string    body    是否使用企业主账号手机号码作为子账号手机号码： Y：是N：否（默认值） 当为Y时，mobile_phone输入无效。
  --new_sub_customer.verification_code
    optional    string    body    验证码，只有输入企业子账号的手机号的情况下，才需要填写该字段。 具体请参见发送短信验证码。
  --permission_ids.[N]
    optional    array<string>    body    申请的权限列表。 支持的权限项请参见下表。当financial_custody为1时，此参数不生效，默认指定权限项：READ_FINANCE_INFO、READ_CONSUME_BILL、SHARE-BIZ-DISCOUNT-TO-SUB。
```

## 请求示例

1. 执行 `hcloud BSS CreateSubEnterpriseAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS CreateSubEnterpriseAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "display_name": "value",
    "financial_custody": 1,
    "new_sub_customer": {
      "customer_name": "value",
      "mobile_phone": "value",
      "password": "value",
      "use_pri_mobile_phone": "value",
      "verification_code": "value"
    },
    "party_id": "value",
    "permission_ids": [
      {}
    ],
    "sub_customer_association_type": 1
  }
}
```

```bash
hcloud BSS CreateSubEnterpriseAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
