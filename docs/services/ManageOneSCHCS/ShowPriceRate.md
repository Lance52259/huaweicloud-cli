# ShowPriceRate

产品批价。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/price/v3.0/rate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-language
    optional    string    header    语言信息。
  --[N].cloud_service_type_code
    required    string    body    云服务类型。
  --[N].region_id
    required    string    body    地域ID。
  --[N].resource_type_code
    required    string    body    资源类型。
  --[N].accumulate_factor_name
    optional    string    body    累积因子名称。
  --[N].accumulate_factor_value
    optional    string    body    累积因子值。
  --[N].az_id
    optional    string    body    可用分区ID。
  --[N].begin_time
    optional    string    body    开始时间。时间为UTC时间，格式：yyyymmddhhmmss。
  --[N].count
    optional    string    body    申请个数。
  --[N].end_time
    optional    string    body    结束时间。时间为UTC时间，格式：yyyymmddhhmmss。
  --[N].extend_params
    optional    string    body    扩展字段。
  --[N].resource_spec_code
    optional    string    body    资源规格。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ShowPriceRate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowPriceRate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "accumulate_factor_name": "value",
    "accumulate_factor_value": "value",
    "az_id": "value",
    "begin_time": "value",
    "cloud_service_type_code": "value",
    "count": "value",
    "end_time": "value",
    "extend_params": "value",
    "region_id": "value",
    "resource_spec_code": "value",
    "resource_type_code": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ShowPriceRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "begin_time": "20161127111111",
    "currency": "USD",
    "end_time": "20171127111111",
    "price": "0.0",
    "symbol": "$",
    "type": "spec"
  },
  {
    "begin_time": "20161127111111",
    "currency": "CNY",
    "end_time": "20171127111111",
    "price": "0.0",
    "symbol": "$",
    "type": "atom"
  }
]
```

## 常见错误码

该云服务暂无内置错误码数据。
