# UpdateBillingItemPrice

设置计费项单价。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/metering/v3.0/billing-items/price`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --billing_items.[N].effective_time
    required    string    body    单价生效时间，单价生效时间所在时区的字符串。示例：2025-06-26 07:00:00
  --billing_items.[N].id
    required    string    body    计费项ID。
  --billing_items.[N].rate_value_hour
    required    string    body    小时单价。
  --billing_items.[N].unit_id
    required    string    body    单位ID。
  --time_zone
    required    string    body    单价生效时间所在时区。
  --billing_items.[N].rate_value_month
    optional    string    body    月单价。
  --description
    optional    string    body    修改原因。
  --domain_id
    optional    string    body    租户ID。通用价格时空，不为空指定租户价格。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "billing_items": [
      {
        "effective_time": "value",
        "id": "value",
        "rate_value_hour": "value",
        "rate_value_month": "value",
        "unit_id": "value"
      }
    ],
    "description": "value",
    "domain_id": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
