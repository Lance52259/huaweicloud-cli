# CreateIndex

在指定的collection中，按照参数创建索引。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/indexes/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --index_param.field_name
    required    string    body    **参数解释：**
    要创建索引的目标字段名称。
    **约束限制：**
    - 长度范围为1到255个字符，支持字母、数字、中划线（-）和下划线（_），大小写敏感。第一个字符只能够是下划线（_）和字母，中划线(-)不得出现在字符串末尾。
    - field_name必须是collection field schema中存在的字段。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --index_param.index_name
    required    string    body    **参数解释：**
    创建的索引名称，collection内唯一。
    **约束限制：**
    长度范围为1到255个字符，支持字母、数字、中划线（-）和下划线（_），大小写敏感。第一个字符只能够是下划线（_）和字母，中划线(-)不得出现在字符串末尾。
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
  --index_param.params.{*}
    optional    object    body    **参数解释：**
    创建的索引的参数配置。
    可以设置的参数：
    -  metric_type：向量度量方式，只有向量索引需要配置。
    - index_type：创建的索引类型。
    - params：对应索引类型的配置参数。
    	1. HNSW索引类型参数：
    		- M：节点的最大度。
    		- efConstruction：构建索引时每个节点邻居数。
    	2. HANNS索引相关参数：
    		- max_degree：节点的最大度数。较大的值提供更高的召回率但增加索引的大小和构建时间。
    		- search_list_size：候选列表的大小。较大的值增加构建索引的时间但提供更高的召回率。
    		- encoding_type: SQ/PQ/HVQ，默认SQ。
    		- pq_code_budget_gb_ratio：PQ 码的大小限制。较大的值提供更高的召回率但增加内存使用量，仅当encoding_type为PQ时生效。
            - hvq_nbits：HVQ码的大小限制。较大的值提高更高的召回率但增加内存使用量，仅当encoding_type为HVQ时生效。
    		- beamwidth：用于搜索的束宽。表示每次搜索迭代中每个查询发出的最大 I/O 请求数，可用于提升索引性能。
    	3. IVF_FLAT索引相关参数：
    		- nlist：聚类的数量。
    		- nprobe：查询聚类的数量。
    
    **约束限制：**
    不涉及。
    
    **取值范围：**
    
    - metric_type: 
    	1. 稠密向量支持度量方式："IP"、"L2"和"COSINE"。
    	2. 稀疏向量支持度量方式："IP"。
    - index_type:
    	1. 稠密向量支持索引类型："HNSW"、"HANNS"和"IVF_FLAT"。
    	2. 稀疏向量支持索引类型："SPARSE_INVERTED_INDEX"和"SPARSE_WAND"。
    	3. 标量字段支持索引类型："INVERTED"。
    - params：
    	1. HNSW索引类型参数：
    		- M：[2, 2048]
    		- efConstruction：[1, 2000]
    	2. HANNS索引相关参数：
    		- max_degree：[1, 512]
    		- search_list_size：[1, 1000]
    		- encoding_type: SQ/PQ/HVQ
    		- pq_code_budget_gb_ratio：(0.0, 1.0]
    		- beamwidth：[1, 16]
    	3. IVF_FLAT索引相关参数：
    		- nlist：[1, 65536]
    		- nprobe：[1, nlist]
            
    **默认值：**
    - metric_type: 
    	1. 稠密向量："L2"。
    	2. 稀疏向量："IP"。
    	3. 标量：无须配置
    - index_type:
    	1. 稠密向量："HANNS"。
    	2. 稀疏向量："SPARSE_INVERTED_INDEX"。
    	3. 标量："INVERTED"。
    - params：对应索引类型的配置参数。
    	1. HNSW索引类型参数：
    		- M：16。
    		- efConstruction：200。
    	2. HANNS索引相关参数：
    		- max_degree：56。
    		- search_list_size：100。
    		- encoding_type: 默认SQ。
    		- pq_code_budget_gb_ratio：0.125。
            - hvq_nbits: 1
    		- beamwidth：4
    	3. IVF_FLAT索引相关参数：
    		- nlist：128
    		- nprobe：8
```

## 请求示例

1. 执行 `hcloud DWR CreateIndex/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR CreateIndex/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collection_name": "value",
    "index_param": {
      "field_name": "value",
      "index_name": "value",
      "params": {
        "{*}": "value"
      }
    },
    "store_name": "value"
  }
}
```

```bash
hcloud DWR CreateIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    描述信息。
    **约束限制：**
    不涉及。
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
  "message": "create index success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.00001001",
  "message": "ErrInvalidParameter: The input parameter is incorrect."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
