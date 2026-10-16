# DescribeIndex

查询指定索引的详细信息。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/indexes/describe`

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
  --index_name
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
```

## 请求示例

```bash
hcloud DWR DescribeIndex/v1 --cli-profile=profileName --collection_name=value --index_name=value --store_name=value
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
  data.store_name
    string    **参数解释：**
    知识仓实例名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.collection_name
    string    **参数解释：**
    collection名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.index_desc.index_name
    string    **参数解释：**
    描述的索引名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.index_desc.field_name
    string    **参数解释：**
    索引对应的字段名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.index_desc.index_params.{*}
    object    **参数解释：**
    索引的参数信息。详情请查阅CreateIndex接口中 index_param结构中params字段的描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.index_desc.index_state
    string    **参数解释：**
    索引状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    -"InProgress"：索引正在构建中或还未开始构建。
    -"Finished"：索引构建完成。
    -"Failed"：索引构建失败。
    **默认取值:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "LMS.00000000",
  "data": {
    "collection_name": "test-collection",
    "index_desc": {
      "field_name": "vector",
      "index_name": "vector_index",
      "index_params": {
        "beamwidth": "4",
        "encoding_type": "PQ",
        "index_type": "HANNS",
        "max_degree": "56",
        "metric_type": "L2",
        "pq_code_budget_gb_ratio": "0.125",
        "search_list_size": "200"
      },
      "index_state": "Finished"
    },
    "store_name": "test-storename"
  },
  "message": "describe index success"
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
