# SearchWoInfo

获取工单相关信息

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`POST /wom/openapi/v1/wos/wo-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --[N]
    optional    array<string>    body    工单信息
```

## 请求示例

1. 执行 `hcloud CraftArtsIPDCenter SearchWoInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CraftArtsIPDCenter SearchWoInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json

```

```bash
hcloud CraftArtsIPDCenter SearchWoInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    工单信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "actual_wo_complete_date": "2023-08-14 00:00:00",
      "actual_wo_start_date": "2023-08-14 00:00:00",
      "completed_qty": 1,
      "data_source": "MANUAL",
      "erp_plan_end_date": "2023-08-14 00:00:00",
      "erp_plan_start_date": "2023-08-14 00:00:00",
      "erp_wo_id": "1457698771257845",
      "erp_wo_order": "QWERTYUI",
      "hold_flag": "0",
      "lot_unit": 1,
      "org_id": "1",
      "parent_wo_id": "1478932452572618",
      "parent_wo_order": "WOP147369",
      "part_desc": "MODEL测试",
      "part_id": "1564789221484123",
      "part_no": "TEST2023",
      "part_revision": "1",
      "site_id": "22DF4572394G485KF502",
      "site_no": "TEST210213",
      "sn_generate_flag": "0",
      "solution_flag": "2",
      "split_flag": "1",
      "wo_id": "1574698325467510369",
      "wo_order": "WOP123456",
      "wo_qty": 100,
      "wo_status": "10",
      "wo_type": "10"
    }
  ],
  "i18n": null,
  "message": "success",
  "status": "200"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IDT.0604xxxx",
  "error_msg": "xxx does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IDT.0604xxxx",
  "error_msg": "xxx does not exist"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
