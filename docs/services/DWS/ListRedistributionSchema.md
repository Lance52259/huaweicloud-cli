# ListRedistributionSchema

获取待重分布表所属模式信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/redistribution/schemas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --db_name
    required    string    query    **参数解释**：
    分页偏移量。
    **约束限制**：
    不涉及。
    **取值范围**：
    ^[a-zA-Z0-9\u4e00-\u9fa5_.+= :@!#-]{0,255}$
    **默认取值**：
    null
  --limit
    optional    integer    query    **参数解释**：
    分页条数。
    **约束限制**：
    不涉及。
    **取值范围**：
    有效值：大于等于1。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    有效值：大于等于0。
    **默认取值**：
    0
  --schema_name
    optional    string    query    **参数解释**：
    schema名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    ^[a-zA-Z0-9\u4e00-\u9fa5_.+= ,:@!#-]{0,2048}$
    **默认取值**：
    null
```

## 请求示例

1. 执行 `hcloud DWS ListRedistributionSchema --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListRedistributionSchema --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1,
    "schema_name": "value"
  }
}
```

```bash
hcloud DWS ListRedistributionSchema --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    请求正常时为固定值 DWS.0000。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  schemas.[N].schema_name
    string    **参数解释**：
    schema名称。
    **取值范围**：
    不涉及。
  schemas.[N].redis_order
    integer    **参数解释**：
    优先级序号。
    **取值范围**：
    大于0的整数
  count
    integer    **参数解释**：
    数据总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "error_code": "DWS.0000",
  "error_msg": "请求处理成功！",
  "schemas": [
    {
      "redis_order": 1024,
      "schema_name": "scheduler"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
