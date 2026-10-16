# ListWorkOrderDetails

分页查询业务受理明细

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/work-orders/{{work_order_id}}/details`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --work_order_id
    required    integer    path    业务受理ID
  --limit
    optional    integer    query    每页的记录数
  --main_search_key
    optional    string    query    容器ID
  --offset
    optional    integer    query    页码，最小值是1，最大值为1000000。默认值是1
  --sim_type
    optional    integer    query    SIM卡类型:3.实体卡
  --status
    optional    integer    query    业务受理明细状态：1成功、2处理中、3失败
```

## 请求示例

1. 执行 `hcloud GSL ListWorkOrderDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListWorkOrderDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "work_order_id": 1
  },
  "query": {
    "limit": 1,
    "main_search_key": "value",
    "offset": 1,
    "sim_type": 1,
    "status": 1
  }
}
```

```bash
hcloud GSL ListWorkOrderDetails --cli-profile=profileName --cli-jsonInput=request.json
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
  work_order_details.[N].id
    integer    业务受理ID
  work_order_details.[N].sim_type
    integer    SIM卡类型:3.实体卡
  work_order_details.[N].status
    integer    业务受理明细状态：1成功、2处理中、3失败
  work_order_details.[N].cid
    string    容器ID
  work_order_details.[N].sim_card_id
    integer    SIM卡标识
  work_order_details.[N].create_time
    string    创建时间
  work_order_details.[N].finish_time
    string    完成时间
  work_order_details.[N].description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "limit": 10,
  "offset": 1,
  "work_order_details": [
    {
      "cid": "8806660527032540000",
      "create_time": "2023-07-14T11:20:00.000+00:00",
      "finish_time": "2023-07-14T11:20:00.000+00:00",
      "id": 5367068399387648,
      "sim_card_id": "6666660527032540666",
      "sim_type": 3,
      "status": 1
    },
    {
      "cid": "8806660527032540001",
      "create_time": "2023-07-14T11:20:00.000+00:00",
      "finish_time": "2023-07-14T11:20:00.000+00:00",
      "id": 5367068399387649,
      "sim_card_id": "6666660527032540667",
      "sim_type": 3,
      "status": 1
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
