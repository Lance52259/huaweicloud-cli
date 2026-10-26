# ListSimPools

查询流量池列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-pools`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --all_billing_cycle
    optional    boolean    query    是否查询近六个月账期标识
  --billing_cycle
    optional    string    query    账期，例如：2021-04
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --pool_name
    optional    string    query    流量池名称
  --status
    optional    array<integer>    query    流量池状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GSL ListSimPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSimPools --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "all_billing_cycle": true,
    "billing_cycle": "value",
    "limit": 1,
    "offset": 1,
    "pool_name": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GSL ListSimPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页记录数
  offset
    integer    页码
  count
    integer    当前查询条件的流量池总数
  pools.[N].id
    integer    流量池标识
  pools.[N].pool_name
    string    流量池名称
  pools.[N].price_plan_name
    string    套餐名称
  pools.[N].price_plan_id
    string    套餐标识
  pools.[N].effective_time
    string    生效时间
  pools.[N].expired_time
    string    失效时间
  pools.[N].billing_cycle
    string    账期
  pools.[N].flow_total
    number    可用流量(查询账期所在月份)，单位MB
  pools.[N].flow_used
    number    已用流量(查询账期所在月份), 单位MB
  pools.[N].flow_left
    number    剩余流量(查询账期所在月份), 单位MB
  pools.[N].quantity
    integer    流量池成员数量
  pools.[N].modify_time
    string    更新时间
  pools.[N].order_id
    integer    批次号
  pools.[N].activated_sim_quantity
    integer    已激活成员数量
  pools.[N].inactive_sim_quantity
    integer    未激活成员数量
  pools.[N].disassembled_sim_quantity
    integer    已拆机成员数量
  pools.[N].order_ids
    string    组成流量池的批次号列表
  pools.[N].status
    integer    流量池状态，0：废弃，1：在用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "pools": [
    {
      "activated_sim_quantity": 2,
      "billing_cycle": "2022-09",
      "disassembled_sim_quantity": 98,
      "effective_time": "2022-08-26T16:00:00.000+00:00",
      "expired_time": "2022-09-26T15:59:59.000+00:00",
      "flow_left": -42.59,
      "flow_total": 60,
      "flow_used": 102.59,
      "id": 1000000000,
      "inactive_sim_quantity": 0,
      "modify_time": "2022-09-22T18:57:15.000+00:00",
      "order_id": 100000000,
      "order_ids": "1000000",
      "pool_name": "流量池名称",
      "price_plan_id": "10000",
      "price_plan_name": "中国联通消费级每月30M联接服务（1年）",
      "quantity": 100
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
  "error_code": "GSL.00011004",
  "error_msg": "账期不合法，请检查！"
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
