# ListSimCardFlowPerDay

批量查询SIM卡日用量接口，支持按天或按月查询。SIM卡标识和容器ID只能选一个参数，天和月也只能选一个参数

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-cards/batch-daily-flow`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --date
    optional    string    body    日期
  --iccids.[N]
    optional    array<string>    body    容器ID
  --month
    optional    string    body    月份
  --sim_card_ids.[N]
    optional    array<integer>    body    sim卡标识
```

## 请求示例

1. 执行 `hcloud GSL ListSimCardFlowPerDay --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ListSimCardFlowPerDay --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "date": "value",
    "iccids": [
      {}
    ],
    "month": "value",
    "sim_card_ids": [
      {}
    ]
  }
}
```

```bash
hcloud GSL ListSimCardFlowPerDay --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].date
    string    日期
  [N].sim_flow.[N].sim_card_id
    integer    sim卡标识
  [N].sim_flow.[N].iccid
    string    容器ID
  [N].sim_flow.[N].flow
    number    流量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "date": "20240801",
    "sim_flow": [
      {
        "flow": 0.98,
        "iccid": "898600xxxxxxxxxx",
        "sim_card_id": 5702790861709056
      },
      {
        "flow": 1,
        "iccid": "898601xxxxxxxxxx",
        "sim_card_id": 5702790861709057
      }
    ]
  },
  {
    "date": "20240802",
    "sim_flow": [
      {
        "flow": 0.98,
        "iccid": "898600xxxxxxxxxx",
        "sim_card_id": 5702790861709056
      },
      {
        "flow": 1,
        "iccid": "898601xxxxxxxxxx",
        "sim_card_id": 5702790861709057
      }
    ]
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
