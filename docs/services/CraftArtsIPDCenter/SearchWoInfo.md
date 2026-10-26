# SearchWoInfo

获取工单相关信息

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`POST /wom/openapi/v1/wos/wo-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N]
    optional    array<string>    body    工单信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CraftArtsIPDCenter SearchWoInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CraftArtsIPDCenter SearchWoInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json

```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CraftArtsIPDCenter SearchWoInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
