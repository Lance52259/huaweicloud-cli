# UpdateBillingItemPrice

设置计费项单价。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/metering/v3.0/billing-items/price`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateBillingItemPrice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
