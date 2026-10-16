# ListProPricePlans

查询套餐列表信息

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/price-plans`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --carrier_type
    optional    integer    query    运营商 101/1 中国移动/中国移动（实体卡） 102/2中国电信/中国电信（实体卡） 3中国联通（实体卡） 201.欧洲 501.中国香港 502.中国澳门 503.泰国 504.日本 505.柬埔寨 506.印度尼西亚 507.马来西亚 508.新加坡 509.斯里兰卡 510.中国台湾 511.孟加拉
  --country_type
    optional    integer    query    国家/地区 1中国香港，2中国澳门，3泰国，4日本，5，柬埔寨，6印尼，7马来西亚，8新加坡，9斯里兰卡，10中国台湾，11孟加拉
  --flow_total
    optional    integer    query    流量总量(MB)
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --location_type
    optional    integer    query    覆盖区域:1.  中国 2.  欧洲 3.  大洋洲 4.  非洲 5.  亚太
  --main_search_key
    optional    string    query    查询关键标识类型：套餐名称 例如中国香港每月10M联接服务
  --network_type
    optional    integer    query    网络制式 1.2g,3g,4g 2.NB
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
```

## 请求示例

1. 执行 `hcloud GSL ListProPricePlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListProPricePlans --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "carrier_type": 1,
    "country_type": 1,
    "flow_total": 1,
    "limit": 1,
    "location_type": 1,
    "main_search_key": "value",
    "network_type": 1,
    "offset": 1
  }
}
```

```bash
hcloud GSL ListProPricePlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页的记录数
  offset
    integer    页码，最小值是1，最大值为1000000。默认值是1.
  count
    integer    记录总数
  price_plans.[N].price_plan_id
    string    套餐ID
  price_plans.[N].price_plan_name
    string    套餐名称
  price_plans.[N].description
    string    描述
  price_plans.[N].flow_total
    integer    流量总量(MB)
  price_plans.[N].package_type
    integer    套餐类型 1基础套餐;2叠加包套餐;如果是国际漫游不区分基础套餐包和叠加包
  price_plans.[N].period
    integer    套餐周期
  price_plans.[N].period_type
    integer    套餐周期类型 10:日;20:月;30:季;40:半年;50:年
  price_plans.[N].effect_type
    integer    套餐生效类型 1.订购后激活使用时生效 2.订购即时生效 3.订购下个月开始生效
  price_plans.[N].silent_period_day
    integer    沉默期
  price_plans.[N].silent_period_unit
    integer    沉默期单位 1.年 2.月 3.日
  price_plans.[N].auto_renew
    boolean    是否自动续订
  price_plans.[N].location_desc
    string    套餐适用区域
  price_plans.[N].location_type
    integer    区域 1.中国 2.欧洲 3.大洋洲 4.非洲 5.亚太
  price_plans.[N].sim_type
    integer    SIM卡类型 1.vSIM 2.eSIM 3.实体卡
  price_plans.[N].carrier_type
    integer    运营商 101/1 中国移动/中国移动（实体卡） 102/2中国电信/中国电信（实体卡） 3中国联通（实体卡） 201.欧洲 501.中国香港 502.中国澳门 503.泰国 504.日本 505.柬埔寨 506.印度尼西亚 507.马来西亚 508.新加坡 509.斯里兰卡 510.中国台湾 511.孟加拉
  price_plans.[N].price
    integer    价格(分)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "price_plans": [
    {
      "auto_renew": false,
      "carrier_type": 2,
      "description": "中国电信每月1M联接服务（实体卡）",
      "effect_type": 1,
      "flow_total": 10,
      "location_desc": "中国",
      "location_type": 1,
      "package_type": 1,
      "period": 1,
      "period_type": 20,
      "price": 1,
      "price_plan_id": "100000",
      "price_plan_name": "中国电信每月1M联接服务（实体卡）",
      "silent_period_day": 6,
      "silent_period_unit": 2,
      "sim_type": 3
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
