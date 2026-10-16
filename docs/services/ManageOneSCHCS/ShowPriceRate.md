# ShowPriceRate

产品批价。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/price/v3.0/rate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneSCHCS ShowPriceRate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowPriceRate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS ShowPriceRate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
