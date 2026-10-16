# UpdateNatGatewayToPeriod

公网NAT网关按需转包。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/nat_gateways/{{nat_gateway_id}}/change_to_period`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nat_gateway_id
    required    string    path    公网NAT网关实例的ID。
  --prepaid_options.is_auto_pay
    optional    boolean    body    下单订购后，是否自动从客户的账户中支付;
    true：自动支付
    false：不自动支付。
  --prepaid_options.is_auto_renew
    optional    boolean    body    是否自动续订；
    true：自动续订
    false：不自动续订
  --prepaid_options.period_num
    optional    integer    body    订购周期数，取值会随运营策略变化。
    period_type为month时，为[1,9]，
    period_type为year时，为[1,3]
  --prepaid_options.period_type
    optional    string    body    订购周期类型，当前支持包月和包年:
    - month: 包月
    - year: 包年
```

## 请求示例

1. 执行 `hcloud NAT UpdateNatGatewayToPeriod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT UpdateNatGatewayToPeriod --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "prepaid_options": {
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    }
  },
  "path": {
    "nat_gateway_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud NAT UpdateNatGatewayToPeriod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS2304211201WYELB"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
