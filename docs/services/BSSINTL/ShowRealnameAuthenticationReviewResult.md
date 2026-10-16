# ShowRealnameAuthenticationReviewResult

功能描述：如果实名认证申请或实名认证变更申请的响应中，显示需要人工审核，使用该接口查询审核结果。

- 云服务：BSSINTL（BSSINTL）
- 接口版本：v2
- 请求方式：`GET /v2/customers/realname-auths/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_id
    required    string    query    客户账号ID。您可以调用[查询客户列表](https://support.huaweicloud.com/intl/zh-cn/api-bpconsole/mc_00021.html)接口获取customer_id。
```

## 请求示例

```bash
hcloud BSSINTL ShowRealnameAuthenticationReviewResult --cli-profile=profileName --customer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  review_result
    integer    实名认证审核结果，只有状态码为200并且已经提交过实名认证请求才返回： 0：审核中1：不通过2：通过
  opinion
    string    审批意见，只有状态码为200并且审核不通过才返回。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "opinion": null,
  "review_result": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
