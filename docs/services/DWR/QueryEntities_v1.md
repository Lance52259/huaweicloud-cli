# QueryEntities

接口用于精确查找与查询条件完全匹配的向量，此操作使用指定的布尔表达式对标量字段进行筛选。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/entities/query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --collection_name
    required    string    body    **参数解释：**
    collection名称，知识仓内唯一。
    **约束限制：**
    长度范围为1到255个字符，支持字母、数字、中划线（-）和下划线（ _ ），大小写敏感。第一个字符只能够是下划线（ _ ）和字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --filter
    required    string    body    **参数解释：**
    用于过滤匹配entity的标量过滤条件。
    **约束限制：**
    要构建标量过滤条件，请参阅filter表达式规则。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --store_name
    required    string    body    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    body    **参数解释：**
    在搜索结果中跳过的记录数。可以将此参数与 top_k 参数结合使用以启用分页。
    **约束限制：**
    与top_k取值的总和应小于16384。
    **取值范围：**
    大于等于0
    **默认取值:**
    0
  --output_fields.[N]
    optional    array<string>    body    **参数解释：**
    field名称列表，配置需与搜索结果一起返回的字段。
    **约束限制：**
    当取值为`["count(*)"]`时，top_k必须为负数，表示统计符合条件的entity数量。
    **取值范围：**
    不涉及。
    **默认取值：**
    `[ ]`，不返回任何额外的字段数据。
  --top_k
    optional    integer    body    **参数解释：**
    返回的entity个数限制。可以将此参数与offset结合使用以启用分页。当取值为负数时，表示返回所有符合条件的数据。
    **约束限制：**
    与offset取值的总和应小于16384。当output_field为`["count(*)"]`时，top_k必须为负数。
    **取值范围：**
    小于等于16384
    **默认取值：**
    10
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWR QueryEntities/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR QueryEntities/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "collection_name": "string",
    "filter": "string",
    "offset": 0,
    "output_fields": [
      {}
    ],
    "store_name": "string",
    "top_k": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWR QueryEntities/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释：**
    返回码。参见错误码章节。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  message
    string    **参数解释：**
    描述信息
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.entities.[N].{*}
    object    **参数解释：**
    collection中的一个基本结构化数据实体，包含向量和标量等字段数据。
    **约束限制：**
    必须满足目标collection field schema。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "entities": [
      {
        "pk": 1,
        "scalar": "文档1",
        "vector": [
          0.324,
          0.21,
          0.2456
        ]
      },
      {
        "pk": 2,
        "scalar": "文档4",
        "vector": [
          0.333,
          0.222,
          0.1116
        ]
      }
    ]
  },
  "message": "query entities success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.00004002",
  "message": "ErrInvalidSearchResult:Fail to parse search result"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
