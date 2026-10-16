# ListSimCards

查询SIM卡列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-cards`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --customer_attribute1
    optional    string    query    自定义属性一
  --customer_attribute2
    optional    string    query    自定义属性二
  --customer_attribute3
    optional    string    query    自定义属性三
  --customer_attribute4
    optional    string    query    自定义属性四
  --customer_attribute5
    optional    string    query    自定义属性五
  --customer_attribute6
    optional    string    query    自定义属性六
  --device_status
    optional    integer    query    设备状态: 1.注册 2.重启 3.在线 4.离线
  --filter_downtime_period
    optional    boolean    query    是否过滤停机保号的卡
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --main_search_key
    optional    string    query    查询关键标识值：根据查询关键标识类型进行查询，例如想根据ICCID=xxx进行查询，则main_search_type=1&main_search_key=xxx
  --main_search_type
    optional    integer    query    查询关键标识类型： 1.容器ID(不同类型卡含义如下:ICCID(实体卡)，EID（eSIM）CID（vSIM)) 2.批次号 3.设备IMEI
  --max_left_flow
    optional    integer    query    最大剩余流量(MB)
  --max_used_flow
    optional    integer    query    最大使用流量(MB)
  --min_left_flow
    optional    integer    query    最小剩余流量(MB)
  --min_used_flow
    optional    integer    query    最小使用流量(MB)
  --msisdn
    optional    string    query    MSISDN
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --order
    optional    string    query    排序的顺序，asc表示顺序排序，desc表示倒序排序，不传则默认asc
  --order_id
    optional    integer    query    订单号
  --order_ids
    optional    array<integer>    query    订单批次号集合
  --price_plan_id
    optional    array<string>    query    套餐id集合，最多支持传30个
  --real_named
    optional    boolean    query    是否已实名认证: true表示是，false表示否，系统SIM卡实名认证状态非实时。
  --sim_status
    optional    integer    query    sim卡状态：
     10.可测试
     11.未激活
     13.可激活
     14.已停用
     20.在用
     30.已拆机
  --sim_type
    optional    integer    query    sim卡类型：
     1.vSIM
     2.eSIM
     3.实体卡
  --sort
    optional    string    query    排序的属性，目前支持:cid（容器ID）、flow_used（已用流量）、flow_left（剩余流量）、act_date（激活时间）、expire_time（到期时间）
  --tag_id
    optional    array<integer>    query    标签ID，最多支持传10个
```

## 请求示例

1. 执行 `hcloud GSL ListSimCards --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSimCards --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "customer_attribute1": "value",
    "customer_attribute2": "value",
    "customer_attribute3": "value",
    "customer_attribute4": "value",
    "customer_attribute5": "value",
    "customer_attribute6": "value",
    "device_status": 1,
    "filter_downtime_period": true,
    "limit": 1,
    "main_search_key": "value",
    "main_search_type": 1,
    "max_left_flow": 1,
    "max_used_flow": 1,
    "min_left_flow": 1,
    "min_used_flow": 1,
    "msisdn": "value",
    "offset": 1,
    "order": "value",
    "order_id": 1,
    "order_ids": [
      "value1"
    ],
    "price_plan_id": [
      "value1"
    ],
    "real_named": true,
    "sim_status": 1,
    "sim_type": 1,
    "sort": "value",
    "tag_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud GSL ListSimCards --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页记录数
  offset
    integer    页码
  count
    integer    总数
  sim_cards.[N].sim_card_id
    integer    sim卡id
  sim_cards.[N].account_id
    string    账户id
  sim_cards.[N].cid
    string    容器ID:不同类型卡含义如下 iccid(实体卡)，eid（eSIM）cid（vSIM)
  sim_cards.[N].sim_pool_id
    integer    流量池ID
  sim_cards.[N].imei
    string    设备IMEI
  sim_cards.[N].sim_status
    integer    sim卡状态：
     10.可测试
     11.未激活
     13.可激活
     14.已停用
     20.在用
     30.已拆机
  sim_cards.[N].device_status
    integer    设备状态：1.注册 2.重启 3.在线 4.离线 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_cards.[N].device_model
    string    设备模组 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_cards.[N].act_date
    string    激活日期 例如2020-01-31T16:00:00.000Z
  sim_cards.[N].device_status_date
    string    设备状态变更时间 例如2020-01-31T16:00:00.000Z (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_cards.[N].node_id
    string    设备标识
  sim_cards.[N].iccid
    string    码号iccid
  sim_cards.[N].network_type
    string    网络类型
  sim_cards.[N].dbm
    string    信号强度 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_cards.[N].signal_level
    string    信号等级:1.差  2.良  3.良  4.优 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_cards.[N].sim_type
    integer    sim卡类型 1.vSIM  2.eSIM  3.实体卡
  sim_cards.[N].tag_names
    string    标签名
  sim_cards.[N].order_id
    integer    批次号
  sim_cards.[N].expire_time
    string    到期时间 例如2021-06-30T00:00:00.000Z
  sim_cards.[N].price_plan_name
    string    在用套餐名
  sim_cards.[N].sim_price_plan_id
    integer    套餐订购实例ID
  sim_cards.[N].flow_left
    number    剩余流量(单位M)，数据默认截止到昨日24点。
  sim_cards.[N].flow_used
    number    已用流量(单位M)，数据默认截止到昨日24点。
  sim_cards.[N].operator_status
    integer    运营商状态 -1.正常（非停机状态） 1.停机（超流量停机） 2.停机（超流量阈值停机） 3.停机（流量池停机） 4.停机（套餐到期停机） 5.停机（主动停机） 6.停机（违规停机） 7.停机（机卡分离停机）
  sim_cards.[N].msisdn
    string    MSISDN
  sim_cards.[N].imsi
    string    IMSI
  sim_cards.[N].customer_attribute1
    string    自定义属性一
  sim_cards.[N].customer_attribute2
    string    自定义属性二
  sim_cards.[N].customer_attribute3
    string    自定义属性三
  sim_cards.[N].customer_attribute4
    string    自定义属性四
  sim_cards.[N].customer_attribute5
    string    自定义属性五
  sim_cards.[N].customer_attribute6
    string    自定义属性六
  sim_cards.[N].real_named
    boolean    是否已实名认证: true表示是，false表示否，系统SIM卡实名认证状态非实时。
  sim_cards.[N].cut_net_flag
    boolean    是否单独断网 true:断网，false:未断网 （当前只支持联通、移动的组池卡，电信卡不限制）
  sim_cards.[N].exceed_cut_net_flag
    boolean    是否达量断网 true:达量断网，false:未达量断网 （当前只支持联通、移动的组池卡，电信卡不限制）
  sim_cards.[N].exceed_cut_net_quota
    integer    达量断网阈值（单位MB 当前仅电信卡支持）
  sim_cards.[N].imei_bind_remain_times
    integer    本月机卡绑定剩余次数（当前仅电信卡支持）
  sim_cards.[N].speed_value
    integer    网络限制速率（单位Kbps,当前电信联通卡支持）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "sim_cards": [
    {
      "account_id": "04eef84xxxxxxxxxxx",
      "act_date": "2022-09-16T01:14:58.000+00:00",
      "cid": "8986xxxxxxxxxx",
      "cut_net_flag": false,
      "exceed_cut_net_flag": false,
      "expire_time": "2023-08-26T15:59:59.000+00:00",
      "flow_left": 30,
      "flow_used": 0,
      "iccid": "8986xxxxxxxxxxx",
      "imsi": "46xxxxxxxxxx",
      "msisdn": "86xxxxxxxxx",
      "operator_status": 5,
      "order_id": 494000000000,
      "price_plan_name": "中国联通消费级每月10M联接服务（1年）",
      "real_named": false,
      "sim_card_id": 4900000000000,
      "sim_pool_id": 4940000000,
      "sim_status": 14,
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "GSL.00016016",
  "error_msg": "5分钟内不允许重复操作，请稍作等待。"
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
