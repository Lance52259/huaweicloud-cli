# UpdatePeriodToOnDemandInstantly

功能描述：客户在自建平台完成包年/包月资源即时转为按需资源计费

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/orders/subscriptions/resources/to-on-demand/instantly`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_ids.[N]
    required    array<string>    body    |参数名称：资源ID列表。| |参数约束以及描述：该参数必填，数组范围限制:1-10，字符长度限制1-64。|
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BSS UpdatePeriodToOnDemandInstantly --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS UpdatePeriodToOnDemandInstantly --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "resource_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BSS UpdatePeriodToOnDemandInstantly --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  to_ondemand_service_results.[N].resource_id
    string    |参数名称：转按需的服务实例id/根资源id| |参数约束以及描述：转按需的服务实例id/根资源id。对应请求体中的资源id。|
  to_ondemand_service_results.[N].result
    string    |参数名称：转按需结果| |参数约束以及描述：转按需结果。SUCCESS：成功；AUDIT：审核中；FAIL：转按需失败。|
  to_ondemand_service_results.[N].error_code
    string    |参数名称：状态码| |参数约束以及描述：状态码，result=FAIL时，必填|
  to_ondemand_service_results.[N].error_msg
    string    |参数名称：错误描述信息| |参数约束以及描述：错误描述信息，result=FAIL时，必填|
  to_ondemand_service_results.[N].order_id
    string    |参数名称：订单Id| |参数约束以及描述：订单Id。result= SUCCESS、 AUDIT时，必填；其他为空。|
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "to_ondemand_service_results": [
    {
      "error_code": null,
      "error_msg": null,
      "order_id": "CS2003********3TZ",
      "resource_id": "0c3248018ed54b1e8e3ecbab1b0989ce",
      "result": "SUCCESS"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
