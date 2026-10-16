# UpdateCustomerAccountAmount

合作伙伴可以为代售类客户账户拨款。

伙伴登录伙伴中心为代售类客户账户拨款请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/zh-cn_topic_0072435147.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/accounts/partner-accounts/adjust-amount`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --amount
    required    number    body    拨款金额。 单位：元。取值大于0且精确到小数点后2位。 注意该值不能大于“查询伙伴账户余额”接口响应消息表2中参数amount - designated_amount的值。
  --customer_id
    required    string    body    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/api-bpconsole/mc_00021.html)接口获取customer_id。
  --indirect_partner_id
    optional    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。 云经销商（二级经销商）给子客户拨款时，需携带该参数。除此之外，该参数不做处理。  说明： 该参数存在的情况下，如果结果返回余额不足，表示对应的二级经销商的余额不足。如果该参数不存在，则余额不足表示调用的伙伴自身账号的余额不足。
```

## 请求示例

```bash
hcloud BSS UpdateCustomerAccountAmount --cli-profile=profileName --amount=1 --customer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transfer_id
    string    事务流水ID，只有成功响应才会返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "transfer_id": "AD2006170735030000ba"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
