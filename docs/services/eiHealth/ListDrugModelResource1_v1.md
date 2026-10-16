# ListDrugModelResource1

查询盘古药物分子大模型。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/drug/drug-model-resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：
    限制量，单次查询总量。
    **约束限制**：
    不涉及
    **取值范围**：
    1-1000
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    偏移量，查询起始偏移。
    **约束限制**：
    不涉及
    **取值范围**：
    0-100000000
    **默认取值**：
    0
  --spec_code
    optional    string    query    **参数解释**：
    规格编码。
    **约束限制**：
    不涉及
    **取值范围**：
    长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --status_list
    optional    array<string>    query    **参数解释**：
    盘古药物分子大模型的订购状态。
    **约束限制**：
    数组数量范围[0-10]，数组元素仅支持Normal|Freeze|Deleted。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud eiHealth ListDrugModelResource1/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListDrugModelResource1/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "spec_code": "value",
    "status_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud eiHealth ListDrugModelResource1/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    总数。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].id
    string    **参数解释**：
    实例ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].resource_id
    string    **参数解释**：
    资源ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].spec_code
    string    **参数解释**：
    规格信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].charge_mode
    string    **参数解释**：
    计费类型。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].project_id
    string    **参数解释**：
    项目ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  resources.[N].status
    string    **参数解释**：
    模型状态。
    **约束限制**：
    不涉及
    **取值范围**：
    - Normal：正常。
    - Freeze：冻结。
    - Deleted：删除。
    **默认取值**：
    不涉及
  resources.[N].create_time
    string    **参数解释**：
    购买时间，UTC时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "resources": [
    {
      "create_time": "2021-09-02T11:51:30Z",
      "id": "string",
      "project_id": "string",
      "resource_id": "string",
      "spec_code": "string",
      "status": "NORMAL"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
