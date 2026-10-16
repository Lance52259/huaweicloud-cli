# ListModelVendors

获取模型供应商列表。

- 云服务：eiHealth（eiHealth）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/model-vendors`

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
    [1-1000]
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    偏移量，查询起始偏移。
    **约束限制**：
    不涉及
    **取值范围**：
    [0-100000000]
    **默认取值**：
    0
  --sort_dir
    optional    string    query    **参数解释**：
    排序方向。
    **约束限制**：
    不涉及
    **取值范围**：
    - acs：升序
    - desc：降序
    **默认取值**：
    desc
  --sort_key
    optional    string    query    **参数解释**：
    排序规则，目前默认创建时间降序。
    **约束限制**：
    不涉及
    **取值范围**：
    - name：根据创建时间排列。
    - status：模型服务状态
    - update_time：根据更新时间排列。
    **默认取值**：
    update_time
  --type
    optional    string    query    **参数解释**：
    供应商类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * system：系统内置
    * custom：自定义
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud eiHealth ListModelVendors/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ListModelVendors/v2 --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value"
  }
}
```

```bash
hcloud eiHealth ListModelVendors/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  model_vendors.[N].id
    string    **参数解释**：
    模型供应商ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].name
    string    **参数解释**：
    模型供应商名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].name_en
    string    **参数解释**：
    模型供应商英文名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].type
    string    **参数解释**：
    模型供应商类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * SYSTEM：预置供应商
    * CUSTOM：自定义供应商
    **默认取值**：
    不涉及
  model_vendors.[N].status
    string    **参数解释**：
    模型服务状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * AVAILABLE：已接入
    * UNAVAILABLE：未接入
    **默认取值**：
    不涉及
  model_vendors.[N].create_time
    string    **参数解释**：
    模型供应商创建时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].update_time
    string    **参数解释**：
    模型供应商修改时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].description
    string    **参数解释**：
    模型供应商描述。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  model_vendors.[N].auth_type
    string    **参数解释**：
    鉴权类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * API_KEY：API Key
    **默认取值**：
    不涉及
  model_vendors.[N].auth_info.ak
    string    **参数解释**：
    ak。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  model_vendors.[N].auth_info.sk
    string    **参数解释**：
    sk。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  model_vendors.[N].auth_info.api_key
    string    **参数解释**：
    api_key。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度为[1-1024]。
    **默认取值**：
    不涉及
  model_vendors.[N].auth_url
    string    **参数解释**：
    内置供应商获取鉴权信息地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  count
    integer    **参数解释**：
    模型供应商个数。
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
  "count": 1,
  "model_vendors": [
    {
      "auth_info": {
        "api_key": "your api_key"
      },
      "auth_type": "API_KEY",
      "create_time": "2025-01-29T02:34:36Z",
      "description": "deepseek",
      "id": "b12a534c-ecb2-5445-a9a2-4fd9b1e4e4e6",
      "name": "deepseek",
      "name_en": "deepseek",
      "status": "AVAILABLE",
      "type": "CUSTOM",
      "update_time": "2025-01-30T02:34:36Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
