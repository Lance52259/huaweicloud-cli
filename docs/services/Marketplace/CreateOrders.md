# CreateOrders

创建订单

- 云服务：Marketplace（Marketplace）
- 接口版本：v1
- 请求方式：`POST /api/mkp-openapi-public/global/v1/order/batch-order`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Service-Transaction-ID
    required    string    header    事务id，Header中的业务幂等性参数，用于幂等操作
  --order_infos.[N].agreement_params.[N].id
    required    string    body    协议id
  --order_infos.[N].agreement_params.[N].verion
    required    string    body    协议版本
  --order_infos.[N].offering_infos.[N].offering_id
    required    string    body    商品id
  --order_infos.[N].order_type
    required    string    body    new：购买新商品
  --order_infos.[N].request_id
    required    string    body    请求id
  --order_infos.[N].auto_pay
    optional    string    body    是否自动支付：
    YES：是
    NO：否
    默认值为“NO”。
  --order_infos.[N].auto_renew
    optional    integer    body    是否自动续费：
    0：否
    1：是
  --order_infos.[N].extend_params
    optional    string    body    JSON字符串，扩展参数
  --order_infos.[N].offering_infos.[N].cycle_number
    optional    integer    body    周期数量
  --order_infos.[N].offering_infos.[N].cycle_type
    optional    string    body    charging_mode=1（包周期）时必填
    周期类型
    “year”：年
    “month”：月
    “day”：日
  --order_infos.[N].offering_infos.[N].extend_params
    optional    string    body    JSON字符串，扩展参数
  --order_infos.[N].offering_infos.[N].linear_attr.measure_id
    optional    integer    body    度量单位id
  --order_infos.[N].offering_infos.[N].linear_attr.value
    optional    integer    body    线性属性值
```

## 请求示例

1. 执行 `hcloud Marketplace CreateOrders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Marketplace CreateOrders --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "order_infos": [
      {
        "agreement_params": [
          {
            "id": "value",
            "verion": "value"
          }
        ],
        "auto_pay": "value",
        "auto_renew": 1,
        "extend_params": "value",
        "offering_infos": [
          {
            "cycle_number": 1,
            "cycle_type": "value",
            "extend_params": "value",
            "linear_attr": {
              "measure_id": 1,
              "value": 1
            },
            "offering_id": "value"
          }
        ],
        "order_type": "value",
        "request_id": "value"
      }
    ]
  }
}
```

```bash
hcloud Marketplace CreateOrders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    返回码
  error_msg
    string    返回描述
  data.[N].order_id
    string    订单id
  data.[N].request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
