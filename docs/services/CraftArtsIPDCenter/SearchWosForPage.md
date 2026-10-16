# SearchWosForPage

分页查询工单

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`POST /wom/openapi/v1/wos/batch-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    页面起始页，从0开始
  --actual_end_time
    optional    string    body    工单实际开工时间所属范围的结束时间
  --actual_start_time
    optional    string    body    工单实际开工时间所属范围的开始时间
  --customer_code
    optional    string    body    客户编码
  --customer_id
    optional    string    body    客户ID
  --customer_name
    optional    string    body    客户名称
  --erp_plan_end_time
    optional    string    body    ERP计划开工时间所属范围的结束时间
  --erp_plan_start_time
    optional    string    body    ERP计划开工时间所属范围的开始时间
  --erp_wo_order
    optional    string    body    ERP工单号
  --extAttrs.[N].name
    optional    string    body    字段名称
  --extAttrs.[N].type
    optional    string    body    字段类型
  --extAttrs.[N].value
    optional    object    body    字段值
  --extendDimension
    optional    string    body    扩展维度
  --hold_flag
    optional    string    body    冻结标识（默认为0）
    * 0：正常
    * 1：冻结
  --part_no
    optional    string    body    产品编码
  --rdmExtensionType
    optional    string    body    实体名称
  --site_no
    optional    string    body    加工区域代码
  --solution_flag
    optional    string    body    工单方案生成标识
    * 0：初始化
    * 1：生成成功
    * 2：生成失败
    * 3：实例化成功
    * 4：实例化失败
    * 8：生成中
    * 9：实例化中
  --split_flag
    optional    string    body    预加工单拆分标识（默认为0）
    * 0：初始化
    * 1：拆分成功
    * 2：拆分失败
  --wo_id
    optional    string    body    工单ID
  --wo_order
    optional    string    body    工单号
  --wo_status_list.[N]
    optional    array<string>    body    工单状态列表
  --wo_type_list.[N]
    optional    array<string>    body    工单类型列表
```

## 请求示例

1. 执行 `hcloud CraftArtsIPDCenter SearchWosForPage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CraftArtsIPDCenter SearchWosForPage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actual_end_time": "value",
    "actual_start_time": "value",
    "customer_code": "value",
    "customer_id": "value",
    "customer_name": "value",
    "erp_plan_end_time": "value",
    "erp_plan_start_time": "value",
    "erp_wo_order": "value",
    "extAttrs": [
      {
        "name": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "extendDimension": "value",
    "hold_flag": "value",
    "part_no": "value",
    "rdmExtensionType": "value",
    "site_no": "value",
    "solution_flag": "value",
    "split_flag": "value",
    "wo_id": "value",
    "wo_order": "value",
    "wo_status_list": [
      {}
    ],
    "wo_type_list": [
      {}
    ]
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud CraftArtsIPDCenter SearchWosForPage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数量
  limit
    integer    每页显示的条目数量
  offset
    integer    页面起始页，从0开始
  data
    object    响应列表数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "count": 1,
    "data": [
      {
        "actual_wo_complete_date": "2023-07-11 00:00:00",
        "actual_wo_start_date": "2023-07-11 00:00:00",
        "completed_qty": 1,
        "created_by": "zhangsan",
        "created_by_name": "张三",
        "created_date": "2023-07-11 00:00:00",
        "data_source": "MANUAL",
        "erp_plan_end_date": "2023-07-11 00:00:00",
        "erp_plan_start_date": "2023-07-11 00:00:00",
        "erp_wo_id": "1457698771257845",
        "erp_wo_order": "QWERTYUI",
        "hold_flag": "0",
        "last_updated_by": "wangwu",
        "last_updated_by_name": "王五",
        "last_updated_date": "2023-07-11 00:00:00",
        "lot_unit": 1,
        "org_code": "1",
        "org_id": "1",
        "parent_wo_id": "1478932452572618",
        "parent_wo_order": "WOP147369",
        "part_desc": "MODEL测试",
        "part_id": "1564789221484123",
        "part_no": "TEST2023",
        "part_revision": "1",
        "production_mode": "10",
        "site_id": "22DF4572394G485KF502",
        "site_no": "TEST210213",
        "sn_generate_flag": "0",
        "solution_flag": "2",
        "split_flag": "1",
        "synchronization_date": "2023-07-11 00:00:00",
        "tenant_id": "xdm_ytjtest",
        "wo_id": "1417639245421830258",
        "wo_order": "WOP123456",
        "wo_qty": 100,
        "wo_status": "10",
        "wo_type": "10"
      }
    ],
    "limit": 20,
    "offset": 0
  },
  "i18n": null,
  "message": "success",
  "status": "200"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IDT.06031001",
  "error_msg": "{0} is required and cannot be empty."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "data": null,
  "i18n": "",
  "message": "API执行异常",
  "status": "500"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
