# DescribeCollection

在知识仓实例下查询指定的collection的信息。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/collections/describe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --collection_name
    required    string    body    **参数解释：**
    collection名称。
    **约束限制：**
    可包含数字、字母和下划线 ( _ ) 。资源名称必须以字母或下划线  ( _ ) 开头。最大长度支持255。
    **取值范围：**
    不涉及。
    **默认取值:**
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
hcloud DWR DescribeCollection/v1 --cli-profile=profileName --collection_name=value --store_name=value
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
  data.store_name
    string    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.collection_name
    string    **参数解释：**
    collection名称。
    **约束限制：**
    可包含数字、字母和下划线 (_)。资源名称必须以字母或下划线 (_) 开头。最大长度支持255。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.fields.[N].field_name
    string    **参数解释：**
    要在集合中创建的字段名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.fields.[N].data_type
    string    **参数解释：**
    字段的数据类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    “Bool”,“Int8”,“Int16”,“Int32”,“Int64”,“Float”,“String”,“Array”,“JSON”,"FloatVector", "SparseFloatVector"。
    **默认取值:**
    不涉及。
  data.fields.[N].primary_key
    boolean    **参数解释：**
    是否是主键字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    true：表示该列将被用作主键。
    false：表示该列不作为主键。
    **默认取值:**
    不涉及。
  data.fields.[N].partition_key
    boolean    **参数解释：**
    是否是partition key。
    **约束限制：**
    不涉及。
    **取值范围：**
    true：表示该列将被用作分区键。
    false：表示该列不作为分区键。
    **默认取值:**
    不涉及。
  data.fields.[N].dim
    string    **参数解释：**
    向量列的维度值。
    **约束限制：**
    field的数据类型是FloatVector, SparseFloatVector时生效。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.fields.[N].max_length
    string    **参数解释：**
    字符串列设置的最大长度值。
    **约束限制：**
    field的数据类型是String或者 Array 元素类型为String类型时生效。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.fields.[N].max_capacity
    string    **参数解释：**
    数组列设置的最大容量值。
    **约束限制：**
    field的数据类型是 Array 类型时生效。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.load_state
    string    **参数解释：**
    标识当前Collection加载状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    1、LoadStateLoaded：表示当前Collection已准备就绪，可正常使用。
    2、LoadStateLoading：表示当前Collection正在load。
    3、LoadStateNotLoad：表示collection未加载。
    **默认取值:**
    不涉及。
  data.description
    string    **参数解释：**
    Collection 的描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.indexes.[N].index_name
    string    **参数解释：**
    描述的索引名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.indexes.[N].field_name
    string    **参数解释：**
    索引对应的字段名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.indexes.[N].index_params.{*}
    object    **参数解释：**
    索引的参数信息。详情请查阅CreateIndex接口中 index_param结构中params字段的描述。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.indexes.[N].index_state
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
  data.entity_num
    integer    **参数解释：**
    collection中的entity数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.partitions_num
    integer    **参数解释：**
    collection中的partition数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.shards_num
    integer    **参数解释：**
    collection中的shard数量。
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
  "data": {
    "collection_name": "test-collection",
    "description": "",
    "entity_num": 0,
    "fields": [
      {
        "data_type": "Int64",
        "field_name": "pk",
        "partition_key": false,
        "primary_key": true
      },
      {
        "data_type": "FloatVector",
        "dim": "3",
        "field_name": "vector",
        "partition_key": false,
        "primary_key": false
      },
      {
        "data_type": "String",
        "field_name": "scalar",
        "max_length": "256",
        "partition_key": false,
        "primary_key": false
      }
    ],
    "indexes": [
      {
        "field_name": "vector",
        "index_name": "vector_index",
        "index_params": {
          "beamwidth": "4",
          "encoding_type": "SQ",
          "index_type": "HANNS",
          "max_degree": "56",
          "metric_type": "L2",
          "search_list_size": "100"
        },
        "index_state": "Finished"
      }
    ],
    "load_state": "LoadStateLoaded",
    "partitions_num": 1,
    "shards_num": 2,
    "store_name": "test-storename"
  },
  "message": "describe collection success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.00003001",
  "message": "ErrCollectionNotFound: Collection not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
