# ReclaimIndirectPartnerAccount

华为云总经销商（一级经销商）可以回收云经销商（二级经销商）的账户余额。

一级经销商在伙伴中心回收二级经销商账户拨款请参见[这里](https://support.huaweicloud.com/usermanual-bpconsole/dp_120205.html)。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/accounts/partner-accounts/indirect-partner-reclaim`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --amount
    required    number    body    回收金额。 华为云总经销商回收的云经销商的账户金额。  说明： 回收金额不能大于云经销商的账户余额。 单位：元。取值大于0且精确到小数点后2位。
  --indirect_partner_id
    required    string    body    云经销商ID。获取方法请参见[查询云经销商列表](https://support.huaweicloud.com/api-bpconsole/espp_00003.html)。
```

## 请求示例

```bash
hcloud BSS ReclaimIndirectPartnerAccount --cli-profile=profileName --amount=1 --indirect_partner_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trans_id
    string    事务流水ID，只有成功响应才会返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "trans_id": "RE2007150151010000fd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
