# ShowSimCard

查询SIM卡详情

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-cards/{{sim_card_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sim_card_id
    required    integer    path    SIM卡标识，如果SIM卡标识传0则表示需要根据iccid处理。可通过[查询SIM卡列表接口](https://support.huaweicloud.com/api-ocgsl/gsl_07_0008.html)获取
  --iccid
    optional    string    query    iccid
```

## 请求示例

```bash
hcloud GSL ShowSimCard --cli-profile=profileName --sim_card_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sim_card_id
    integer    sim卡id
  account_id
    string    账户id
  cid
    string    容器ID:不同类型卡含义如下 iccid(实体卡)，eid（eSIM）cid（vSIM)
  sim_pool_id
    integer    流量池ID
  imei
    string    设备IMEI
  sim_status
    integer    sim卡状态：
     10.可测试
     11.未激活
     13.可激活
     14.已停用
     20.在用
     30.已拆机
  device_status
    integer    设备状态：1.注册 2.重启 3.在线 4.离线 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  device_model
    string    设备模组 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  act_date
    string    激活日期 例如2020-01-31T16:00:00.000Z
  device_status_date
    string    设备状态变更时间 例如2020-01-31T16:00:00.000Z (该参数只有ESIM、VSIM返回, 实体卡返回null)
  node_id
    string    设备标识
  iccid
    string    码号iccid
  network_type
    string    网络类型
  dbm
    string    信号强度 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  signal_level
    string    信号等级:1.差  2.良  3.良  4.优 (该参数只有ESIM、VSIM返回, 实体卡返回null)
  sim_type
    integer    sim卡类型 1.vSIM  2.eSIM  3.实体卡
  tag_names
    string    标签名
  order_id
    integer    批次号
  expire_time
    string    到期时间 例如2021-06-30T00:00:00.000Z
  price_plan_name
    string    在用套餐名
  sim_price_plan_id
    integer    套餐订购实例ID
  flow_left
    number    剩余流量(单位M)，数据默认截止到昨日24点。
  flow_used
    number    已用流量(单位M)，数据默认截止到昨日24点。
  operator_status
    integer    运营商状态 -1.正常（非停机状态） 1.停机（超流量停机） 2.停机（超流量阈值停机） 3.停机（流量池停机） 4.停机（套餐到期停机） 5.停机（主动停机） 6.停机（违规停机） 7.停机（机卡分离停机）
  msisdn
    string    MSISDN
  imsi
    string    IMSI
  customer_attribute1
    string    自定义属性一
  customer_attribute2
    string    自定义属性二
  customer_attribute3
    string    自定义属性三
  customer_attribute4
    string    自定义属性四
  customer_attribute5
    string    自定义属性五
  customer_attribute6
    string    自定义属性六
  real_named
    boolean    是否已实名认证: true表示是，false表示否，系统SIM卡实名认证状态非实时。
  cut_net_flag
    boolean    是否单独断网 true:断网，false:未断网 （当前只支持联通、移动的组池卡，电信卡不限制）
  exceed_cut_net_flag
    boolean    是否达量断网 true:达量断网，false:未达量断网 （当前只支持联通、移动的组池卡，电信卡不限制）
  exceed_cut_net_quota
    integer    达量断网阈值（单位MB 当前仅电信卡支持）
  imei_bind_remain_times
    integer    本月机卡绑定剩余次数（当前仅电信卡支持）
  speed_value
    integer    网络限制速率（单位Kbps,当前电信联通卡支持）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_id": "04eexxxxxxxxx",
  "act_date": "2022-09-16T01:14:58.000+00:00",
  "cid": "8986xxxxxxxxxxxxxxxxxxxx",
  "cut_net_flag": false,
  "exceed_cut_net_flag": false,
  "expire_time": "2023-08-26T15:59:59.000+00:00",
  "flow_left": 10,
  "flow_used": 0,
  "iccid": "8986xxxxxxxxxxxxxxxx",
  "imsi": "46xxxxxxxx",
  "msisdn": "86xxxxxxxx",
  "operator_status": 5,
  "order_id": 10000000000000000,
  "price_plan_name": "中国联通消费级每月10M联接服务（1年）",
  "real_named": false,
  "sim_card_id": 10000000000000000,
  "sim_pool_id": 10000000000000000,
  "sim_price_plan_id": 10000000000000000,
  "sim_status": 14,
  "sim_type": 3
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
