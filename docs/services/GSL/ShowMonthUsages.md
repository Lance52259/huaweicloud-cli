# ShowMonthUsages

设备月用量统计

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-cards/month-usages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --billing_cycles.[N]
    required    array<string>    body    账期，最多支持传入本月在内的6个月账期，例如[2022-07, 2022-06]，不支持传入未来账期。
  --iccids.[N]
    optional    array<string>    body    iccid列表，最多支持传入500个iccid。sim_card_ids与iccids不能同时为空，sim_card_ids参数为空则根据iccids参数处理
  --sim_card_ids.[N]
    optional    array<integer>    body    sim卡id列表，最多支持传入500个SIM卡id。sim_card_ids与iccids不能同时为空，sim_card_ids参数为空则根据iccids参数处理
```

## 请求示例

1. 执行 `hcloud GSL ShowMonthUsages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL ShowMonthUsages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "billing_cycles": [
      {}
    ],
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
hcloud GSL ShowMonthUsages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  month_usages.[N].sim_card_id
    integer    SIM卡ID
  month_usages.[N].iccid
    string    iccid
  month_usages.[N].flow_usages.[N].billing_cycle
    string    账期
  month_usages.[N].flow_usages.[N].flow_used
    number    已用流量（MB）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "month_usages": [
    {
      "flow_usages": [
        {
          "billing_cycle": "202207",
          "flow_used": 85.27
        }
      ],
      "iccid": "A4710226018477568123",
      "sim_card_id": 4710226018477568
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
