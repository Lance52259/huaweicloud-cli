# ListSqlPlanAction

查询SQL执行计划绑定情况。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/sql/{{node_id}}/plans/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    required    string    path    **参数解释**:
    节点ID，仅支持非日志类型的CN或主DN、备DN节点。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --offset
    required    string    body    **参数解释**:
    SQL执行计划起始页码。
    **约束限制**:
    不涉及。
    **取值范围**:
    大于等于0的整数。
    **默认取值**:
    不涉及。
  --page_size
    required    string    body    **参数解释**:
    SQL执行计划每页显示数量。
    **约束限制**:
    不涉及。
    **取值范围**:
    整数，1~100。
    **默认取值**:
    不涉及。
  --sql_id
    required    string    body    **参数解释**:
    归一化的SQL ID
    **约束限制**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListSqlPlanAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListSqlPlanAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "offset": "value",
    "page_size": "value",
    "sql_id": "value"
  },
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ListSqlPlanAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    sql执行计划总数。
    **取值范围**:
    不涉及。
  sql_plan_bind_state_list.[N].outline
    string    **参数解释**:
    当前计划的概览。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  sql_plan_bind_state_list.[N].cost
    string    **参数解释**:
    SQL执行计划的开销。
    **取值范围**:
    不涉及。
  sql_plan_bind_state_list.[N].status
    string    **参数解释**:
    绑定状态。
    **取值范围**:
    - bind：绑定。
    - drop：解绑。
  sql_plan_bind_state_list.[N].sql_hash
    string    **参数解释**:
    SQL文本的哈希值。
    **取值范围**:
    不涉及。
  sql_plan_bind_state_list.[N].plan_id
    string    **参数解释**:
    SQL执行计划ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sql_plan_bind_state_list": [
    {
      "cost": "84178.87",
      "outline": "begin_outline_data\nuse_hash_agg(@\"sel$1\")\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\" root.ad2@\"sel$1\" root.item@\"sel$1\")\nLeading(@\"sel$1\" ((((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\") root.ad2@\"sel$1\") root.item@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\" root.ad2@\"sel$1\")\nLeading(@\"sel$1\" (((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\") root.ad2@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\" root.promotion@\"sel$1\")\nLeading(@\"sel$1\" ((((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\") root.promotion@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\" root.customer@\"sel$1\")\nLeading(@\"sel$1\" (((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\") root.customer@\"sel$1\"))\nNestLoop(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\" root.store@\"sel$1\")\nLeading(@\"sel$1\" ((root.store_sales@\"sel$1\" root.store_returns@\"sel$1\") root.store@\"sel$1\"))\nHashJoin(@\"sel$1\" root.store_sales@\"sel$1\" root.store_returns@\"sel$1\")\nLeading(@\"sel$1\" (root.store_sales@\"sel$1\" root.store_returns@\"sel$1\"))\nTableScan(@\"sel$1\" root.store_sales@\"sel$1\")\nIndexOnlyScan(@\"sel$1\" root.store_returns@\"sel$1\" store_returns_pkey)\nIndexScan(@\"sel$1\" root.store@\"sel$1\" store_pkey)\nNestLoop_Index(@\"sel$1\" root.store@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexScan(@\"sel$1\" root.customer@\"sel$1\" customer_pkey)\nNestLoop_Index(@\"sel$1\" root.customer@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexOnlyScan(@\"sel$1\" root.promotion@\"sel$1\" promotion_pkey)\nNestLoop_Index(@\"sel$1\" root.promotion@\"sel$1\", (root.store_sales@\"sel$1\"))\nIndexScan(@\"sel$1\" root.ad2@\"sel$1\" customer_address_pkey)\nNestLoop_Index(@\"sel$1\" root.ad2@\"sel$1\", (root.customer@\"sel$1\"))\nIndexScan(@\"sel$1\" root.item@\"sel$1\" item_pkey)\nNestLoop_Index(@\"sel$1\" root.item@\"sel$1\", (root.store_sales@\"sel$1\"))\nversion(\"1.0.0\")\nend_outline_data",
      "plan_id": "378071839",
      "sql_hash": "400834521",
      "status": "bind"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
