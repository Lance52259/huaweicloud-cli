# HybridSearch

基于相似度匹配的查询方式，用于查找与给定多个向量进行相似性搜索，支持密集向量，稀疏向量等多路召回，并对结果进行重排处理，最终返回指定的 Top K 个最相似的 Entity。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/entities/hybrid-search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --collection_name
    required    string    body    **参数解释：**
    collection名称，知识仓内唯一。
    约束限制：
    长度范围为1到255个字符，支持字母、数字、中划线（-）和下划线（ _ ），大小写敏感。第一个字符只能够是下划线（ _ ）和字母，中划线(-)不得出现在字符串末尾。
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
  --sub_search.[N].vector.[N]
    required    array<object>    body    **参数解释：**
    要搜索的向量字段数据。
    **约束限制：**
    与collection field schema中定义的对应向量字段的类型和维度一致。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sub_search.[N].vector_field
    required    string    body    **参数解释：**
    要搜索的向量字段名称。
    **约束限制：**
    必须是collection field schema中存在的向量字段名称。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  --offset
    optional    integer    body    **参数解释：**
    在搜索结果中跳过的记录数。可以将此参数与 top_k 参数结合使用以启用分页。
    **约束限制：**
    1.与top_k取值的总和应小于16384。
    2.当sub_search数量为1时，以sub_search中的top_k和offset为准。
    **取值范围：**
    大于等于0
    **默认取值：**
    0
  --output_fields.[N]
    optional    array<string>    body    **参数解释：**
    field名称列表，配置需与搜索结果一起返回的字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    `[ ]`，不返回任何额外的字段数据。
  --rerank.params.{*}
    optional    object    body    **参数解释：**
    rerank策略的算法参数。
    可以设置的参数：
    - k：平滑值。（仅对rrf策略生效）
    - weights：各个向量搜索结果的权值。（仅对weighted策略生效，且当策略为weighted时该参数必填）
    重排序的策略名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    - weights：[0, 1]
    - k：(0, 16384)
    **默认取值：**
    - k：60
  --rerank.strategy
    optional    string    body    **参数解释：**
    重排序的策略名称。
    **约束限制：**
    不涉及
    **取值范围：**
    `["weighted", "rrf"]`
    默认取值:
    "rrf"
  --sub_search.[N].filter
    optional    string    body    **参数解释：**
    用于过滤匹配entity的标量过滤条件。可以将此设置为空字符串以跳过标量过滤。
    **约束限制：**
    要构建标量过滤条件，请参阅filter表达式规则。
    **取值范围：**
    不涉及。
    **默认取值：**
    空字符串，不进行标量过滤。
  --sub_search.[N].offset
    optional    integer    body    **参数解释：**
    在搜索结果中跳过的记录数。可以将此参数与 top_k 参数结合使用以启用分页。
    **约束限制：**
    1.与top_k取值的总和应小于16384。
    2.当sub_search数量为1时才生效。
    **取值范围：**
    大于等于0
    **默认取值:**
    0
  --sub_search.[N].params.{*}
    optional    object    body    **参数解释：**
    额外的搜索参数配置。
    可以配置的参数：
    * ef: 每个查询的邻居候选集大小。候选集越大，搜索的精度越高，但是搜索时间也会随之增加。（仅对HNSW索引类型生效）
    * search_list: 候选列表的大小，越大召回率越高，但性能会下降。（仅对HANNS索引类型生效）
    * cut_off_frequency: 通过停用词出现频率决定是否作为查询结果。（仅对稀疏向量搜索生效）
    
    **约束限制：**
    不涉及。
    **取值范围：**
    当sub_search数量为1时：
     ef: [top_k + offset, int32_max]
     search_list: [top_k + offset, int32_max]
     cut_off_frequency：[0, 1.0]
    当sub_search数量大于1时：
     ef: [top_k, int32_max]
     search_list: [top_k, int32_max]
     cut_off_frequency：[0, 1.0]
    
    **默认取值:** 
    当sub_search数量为1时：
     ef: top_k + offset
     search_list: top_k + offset
     cut_off_frequency: 0
    当sub_search数量大于1时：
     ef: top_k
     search_list: top_k
     cut_off_frequency: 0
  --sub_search.[N].top_k
    optional    integer    body    **参数解释：**
    返回的entity个数限制。可以将此参数与offset结合使用以启用分页。
    **约束限制：**
    当sub_search数量为1时，top_k与offset取值的总和应小于16384。
    **取值范围：**
    `[1, 16384]`
    **默认取值：**
    10
  --top_k
    optional    integer    body    **参数解释：**
    返回的entity个数限制。可以将此参数与offset结合使用以启用分页。
    **约束限制：**
    1.与offset取值的总和应小于16384。
    2.当sub_search数量为1时，以sub_search中的top_k和offset为准。
    **取值范围：**
    `[1, 16384]`
    **默认取值:**
    10
```

## 请求示例

1. 执行 `hcloud DWR HybridSearch/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR HybridSearch/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collection_name": "value",
    "offset": 1,
    "output_fields": [
      {}
    ],
    "rerank": {
      "params": {
        "{*}": "value"
      },
      "strategy": "value"
    },
    "store_name": "value",
    "sub_search": [
      {
        "filter": "value",
        "offset": 1,
        "params": {
          "{*}": "value"
        },
        "top_k": 1,
        "vector": [
          {}
        ],
        "vector_field": "value"
      }
    ],
    "top_k": 1
  }
}
```

```bash
hcloud DWR HybridSearch/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
        "distance": 0.016393442,
        "id": 3,
        "scalar": "文档3",
        "vector": [
          0.314,
          0.251,
          0.236
        ]
      },
      {
        "distance": 0.016129032,
        "id": 1,
        "scalar": "文档1",
        "vector": [
          0.324,
          0.21,
          0.2456
        ]
      }
    ]
  },
  "message": "search entities success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.00001001",
  "message": "ErrInvalidParameter : the input parameter is incorrect."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
