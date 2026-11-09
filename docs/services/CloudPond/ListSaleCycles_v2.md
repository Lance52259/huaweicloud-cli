# ListSaleCycles

查询可购买的销售周期

- 云服务：CloudPond（CloudPond）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/sale-cycles`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --zone_code
    optional    string    query    地区编码
```

## 请求示例

```bash
hcloud CloudPond ListSaleCycles/v2 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sale_cycles.[N].pay_mode
    string    包周期付款类型
    - FULL: 全预付
    - HALF：半预付
    - PAID_BY_YEAR：按年付费
    - ZERO_PAID_BY_YEAR：零预付-按年
  sale_cycles.[N].period_type
    string    包周期类型
    - year：包年
  sale_cycles.[N].period_num.[N]
    array<integer>    销售周期取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sale_cycles": [
    {
      "pay_mode": "FULL",
      "period_num": [
        0
      ],
      "period_type": "year"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
