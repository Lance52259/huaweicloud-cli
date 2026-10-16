# ListSimDeviceMultiply

通过cid或全量查询三网卡列表

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`GET /v1/sim-cards-multiply`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cid
    optional    string    query    cid
  --limit
    optional    integer    query    分页查询时每页显示的记录数，默认值为10，取值范围为10-500的整数
  --offset
    optional    integer    query    分页查询时的页码数，默认值为1，取值范围为1-1000000的整数
  --online_carrier
    optional    integer    query    在线运营商标识
  --order_id
    optional    integer    query    批次号
  --sim_card_id
    optional    integer    query    sim卡id
  --version
    optional    integer    query    三网卡版本信息
```

## 请求示例

1. 执行 `hcloud GSL ListSimDeviceMultiply --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSimDeviceMultiply --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cid": "value",
    "limit": 1,
    "offset": 1,
    "online_carrier": 1,
    "order_id": 1,
    "sim_card_id": 1,
    "version": 1
  }
}
```

```bash
hcloud GSL ListSimDeviceMultiply --cli-profile=profileName --cli-jsonInput=request.json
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
  sim_cards.[N].cid
    string    三网卡标识
  sim_cards.[N].online_carrier
    integer    在线运营商标识
  sim_cards.[N].network_switch_policy_id
    integer    网络切换策略id
  sim_cards.[N].policy_name
    string    网络切换策略名称
  sim_cards.[N].version
    integer    版本信息
  sim_cards.[N].iccid_mobile
    string    移动网络iccid
  sim_cards.[N].iccid_unicom
    string    联通网络iccid
  sim_cards.[N].iccid_telcom
    string    电信网络iccid
  sim_cards.[N].order_id
    integer    批次号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 100,
  "limit": 10,
  "offset": 1,
  "sim_cards": [
    {
      "cid": "TN123xxx",
      "iccid_mobile": "TN121xxx",
      "iccid_telcom": "TN123xxx",
      "iccid_unicom": "TN122xxx",
      "network_switch_policy_id": 3639843601089536,
      "online_carrier": 1,
      "order_id": 3639843601089536,
      "policy_name": "默认策略",
      "sim_card_id": 158123456,
      "version": "SDK版"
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
