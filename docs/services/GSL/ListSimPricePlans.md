# ListSimPricePlans

SIM卡套餐列表查询，实体卡只会有一个套餐，eSIM/vSIM可能会有多个套餐

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-price-plans`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sim_card_id
    required    integer    query    SIM卡标识，可通过[查询SIM卡列表接口](https://support.huaweicloud.com/api-ocgsl/gsl_07_0008.html)获取
  --iccid
    optional    string    query    iccid，传入的SIM卡标识（sim_card_id）为0,则根据iccid进行处理
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --real_time
    optional    boolean    query    是否查实时流量
```

## 请求示例

1. 执行 `hcloud GSL ListSimPricePlans --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSimPricePlans --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "iccid": "value",
    "limit": 1,
    "offset": 1,
    "real_time": true,
    "sim_card_id": 1
  }
}
```

```bash
hcloud GSL ListSimPricePlans --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    套餐实例id
  [N].account_id
    string    账户id
  [N].sim_card_id
    integer    sim卡id
  [N].status
    integer    套餐状态:0 已删除 1 可激活 2 在用 3. 使用完 4. 可激活 5 已停用 6. 启用失败
  [N].price_plan_id
    string    套餐id
  [N].cid
    string    容器ID:不同类型卡含义如下 iccid(实体卡)，eid（eSIM）cid（vSIM)
  [N].order_id
    string    订单id
  [N].create_time
    string    创建时间 例如2020-08-24T07:57:56.000Z
  [N].active_time
    string    激活时间 例如2020-10-31T16:00:00.000Z
  [N].stop_time
    string    停用时间 2021-10-31T16:00:00.000Z
  [N].flow_total
    number    总流量(MB)
  [N].flow_used
    number    已使用流量(MB)
  [N].flow_left
    number    剩余流量(MB)
  [N].using
    string    是否使用中(0：否 1：是)
  [N].price_plan_name
    string    套餐名
  [N].description
    string    描述
  [N].package_type
    integer    套餐类型: 0.非自动续费 1.自动续费
  [N].effect_type
    integer    生效类型: 1.订购后激活使用时生效 2.订购即时生效 3.订购下个月开始生效
  [N].silent_period_day
    integer    沉默期
  [N].silent_period_unit
    integer    沉默期单位: 1.年 2.月 3.日
  [N].auto_renew
    integer    自动续订: 0.不自动续订 1.继续续订
  [N].location_desc
    string    位置信息:1.  中国 2.  欧洲 3.  大洋洲 4.  非洲5.  亚太
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "account_id": "04eexxxxxxxxxxxx",
    "active_time": "2022-09-16T01:14:58.000+00:00",
    "auto_renew": 0,
    "cid": "8986xxxxxxxxxx",
    "create_time": "2022-09-16T03:21:22.000+00:00",
    "effect_type": 1,
    "flow_left": 30,
    "flow_total": 30,
    "flow_used": 0,
    "id": 100000000000,
    "location_desc": "中国",
    "package_type": 1,
    "partner": 1,
    "partner_pid": "10001",
    "price_plan_id": "100001",
    "price_plan_name": "中国联通消费级每月30M联接服务（1年）",
    "silent_period_day": 6,
    "silent_period_unit": 2,
    "sim_card_id": 100000000000,
    "status": 2,
    "using": "0"
  }
]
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
