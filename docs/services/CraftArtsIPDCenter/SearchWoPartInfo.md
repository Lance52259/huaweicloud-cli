# SearchWoPartInfo

获取工单产品信息

- 云服务：CraftArtsIPDCenter（CraftArtsIPDCenter）
- 接口版本：v1
- 请求方式：`GET /wom/openapi/v1/wos/wo-part-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --wo_order
    required    string    query    工单号
  --wo_id
    optional    string    query    工单号ID
```

## 请求示例

```bash
hcloud CraftArtsIPDCenter SearchWoPartInfo --cli-profile=profileName --wo_order=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  wo_info.rdmExtensionType
    string    实体名称
  wo_info.extendDimension
    string    扩展维度
  wo_info.extAttrs.[N].name
    string    字段名称
  wo_info.extAttrs.[N].value
    object    字段值
  wo_info.extAttrs.[N].type
    string    字段类型
  wo_info.wo_id
    string    工单ID
  wo_info.wo_order
    string    工单号
  wo_info.erp_wo_id
    string    ERP工单ID
  wo_info.erp_wo_order
    string    ERP工单号
  wo_info.parent_wo_id
    string    父项工单ID
  wo_info.parent_wo_order
    string    父项工单号
  wo_info.wo_type
    string    工单类型
    * 10：生产工单
    * 20：返工工单
    * 30：预加工工单
  wo_info.part_id
    string    产品编码ID
  wo_info.part_no
    string    产品编码
  wo_info.part_desc
    string    产品描述
  wo_info.part_revision
    string    版本
  wo_info.lot_unit
    integer    产品单LOT批量
  wo_info.wo_qty
    integer    工单批量
  wo_info.site_id
    string    加工区域ID
  wo_info.site_no
    string    加工区域代码
  wo_info.completed_qty
    integer    完工数量
  wo_info.wo_status
    string    工单状态
    * 10：初始化
    * 20：已排产
    * 30：已下发
    * 40：开始生产
    * 50：工单完工
    * 60：工单关闭
    * 10000：已取消
  wo_info.hold_flag
    string    冻结标识（默认为0）
    * 0：正常
    * 1：冻结
  wo_info.split_flag
    string    预加工单拆分标识（默认为0）
    * 0：初始化
    * 1：拆分成功
    * 2：拆分失败
  wo_info.solution_flag
    string    工单方案生成标识（默认为0）
    * 0：初始化
    * 1：生成成功
    * 2：生成失败
    * 3：实例化成功
    * 4：实例化失败
    * 8：生成中
    * 9：实例化中
  wo_info.sn_generate_flag
    string    SN展开标识（默认为0）
    * 0：初始化 
    * 1：生成成功
    * 2：生成失败
  wo_info.erp_plan_start_date
    string    ERP计划开工时间
  wo_info.erp_plan_end_date
    string    ERP计划完工时间
  wo_info.data_source
    string    数据来源
  wo_info.actual_wo_start_date
    string    工单实际开工时间
  wo_info.actual_wo_complete_date
    string    工单实际完工时间
  wo_info.org_id
    string    组织号ID
  wo_info.customer_id
    string    客户ID
  wo_info.customer_code
    string    客户编码
  wo_info.customer_name
    string    客户名称
  part_info.part_id
    string    编码ID
  part_info.part_no
    string    编码
  part_info.part_desc_en
    string    编码英文描述
  part_info.part_desc
    string    编码描述
  part_info.part_desc_ext
    string    对外描述
  part_info.part_desc_ext_en
    string    对外英文描述
  part_info.status
    integer    记录状态
    * 10：草稿
    * 20：发布
    * 30：锁定
    * 40：失效
  part_info.part_status
    integer    编码状态，业务应用
  part_info.bulk_picked_flag
    string    是否大量领用
    * Y：是
    * N：否
  part_info.model
    string    编码型号
  part_info.ext_model
    string    对外型号
  part_info.ext_model_4print
    string    打印的对外型号
  part_info.part_template_type
    string    模板类型
  part_info.product_name
    string    产品名称
  part_info.product_family_name
    string    产品簇名称
  part_info.product_line
    string    产品线
  part_info.default_workstep_info_id
    string    默认的标准工序ID
  part_info.container_part_flag
    string    是否是容器编码
  part_info.container_capacity
    number    容器容量
  part_info.revision_control_flag
    string    是否版本控制
  part_info.setup_flag
    string    是否装联
    * Y：是
    * N：否
  part_info.sn_type
    integer    物料采集的SN类别
  part_info.part_check_flag
    string    是否采集并校验编码
  part_info.preform_type
    integer    预置处理类型
  part_info.unit
    string    单位
  part_info.inventory_item_id
    string    ERP库存项ID
  part_info.planning_make_buy_code
    string    制造或购买
  part_info.part_grp_id
    string    Part组ID
  part_info.part_grp_no
    string    Part组编码
  part_info.category_code
    string    物料分类
  part_info.category_name
    string    物料类别名称
  part_info.product_flag
    string    是否产品
    * Y：是
    * N：否
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "part_info": {
      "bulk_picked_flag": "N",
      "category_code": "0302",
      "category_name": "制成板",
      "container_capacity": 0,
      "container_part_flag": "N",
      "default_workstep_info_id": "157489325467962165",
      "ext_model": "Default",
      "ext_model_4print": "Default",
      "inventory_item_id": "1",
      "model": "HK537RX60",
      "part_check_flag": "Y",
      "part_desc": "MODEL测试",
      "part_desc_en": "MODEL测试",
      "part_desc_ext": "MODEL测试001",
      "part_desc_ext_en": "MODEL测试001",
      "part_grp_id": "9179546248489855254588",
      "part_grp_no": "0728",
      "part_id": "147258369159753246",
      "part_no": "012254736",
      "part_status": 1,
      "part_template_type": "AI",
      "planning_make_buy_code": "1",
      "preform_type": 0,
      "product_family_name": "WIFI001",
      "product_flag": "1",
      "product_line": "网络",
      "product_name": "VIP888",
      "revision_control_flag": "Y",
      "setup_flag": "Y",
      "sn_type": 0,
      "status": 20,
      "unit": "PCS"
    },
    "wo_info": {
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
      "wo_id": "1417639245421830258",
      "wo_order": "WOP123456",
      "wo_qty": 100,
      "wo_status": "10",
      "wo_type": "10"
    }
  },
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
