# ListFlowBySimCards

批量查询实体卡流量

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-price-plans/usage/batch-query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --iccids.[N]
    optional    array<string>    body    iccid列表（三网卡不支持），最大支持50，且iccid和sim_card_id列表二选一
  --sim_card_ids.[N]
    optional    array<integer>    body    sim_card_id列表，最大支持50，且iccid和sim_card_id列表二选一
```

## 请求示例

1. 执行 `hcloud GSL ListFlowBySimCards --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListFlowBySimCards --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "iccids": [
      {}
    ],
    "sim_card_ids": [
      {}
    ]
  }
}
```

```bash
hcloud GSL ListFlowBySimCards --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    integer    套餐实例ID
  [N].account_id
    string    账户ID
  [N].sim_card_id
    integer    sim卡ID
  [N].price_plan_id
    string    套餐ID
  [N].price_plan_name
    string    套餐名称
  [N].iccid
    string    ICCID
  [N].flow_total
    number    总流量(MB),两位小数
  [N].flow_used
    number    已使用流量(MB),两位小数
  [N].flow_left
    number    剩余流量(MB),两位小数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "account_id": "04eexxxxxxxxxx",
    "flow_left": 30,
    "flow_total": 30,
    "flow_used": 0,
    "iccid": "898606xxxxxxxxxxxx",
    "id": 100000000000,
    "price_plan_id": "10001",
    "price_plan_name": "中国联通消费级每月30M联接服务（1年）",
    "sim_card_id": 100000000000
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
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "GSL.00010001",
  "error_msg": "请求携带的token无效。"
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
