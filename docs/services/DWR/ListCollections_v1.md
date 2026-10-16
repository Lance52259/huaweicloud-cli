# ListCollections

列举指定知识仓实例中所有的collections。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/collections/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --store_name
    required    string    body    **参数解释：**
    知识仓实例名称，region内唯一。
    **约束限制：**
    长度范围为3到63个字符，支持小写字母、数字、中划线（-），第一个字符只能够是小写字母，中划线(-)不得出现在字符串末尾。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --detail
    optional    boolean    body    **参数解释：**
    列举collection的详细信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    true 或者 false。
    **默认取值:**
    false。
```

## 请求示例

```bash
hcloud DWR ListCollections/v1 --cli-profile=profileName --store_name=value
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
  data.collections.[N]
    array<string>    **参数解释：**
    知识仓实例下所有collection名称列表。
    **约束限制：**
    不涉及。
  data.details.[N].collection_name
    string    **参数解释：**
    collection名称。
    **约束限制：**
    可包含数字、字母和下划线 ( _ )。资源名称必须以字母或下划线 ( _ ) 开头。最大长度支持255。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.details.[N].index_num
    integer    **参数解释：**
    索引数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.details.[N].entity_num
    integer    **参数解释：**
    collection中的entity数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.details.[N].load_state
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
  data.details.[N].create_time
    string    **参数解释：**
    创建时间。
    **约束限制：**
    格式为“yyyy-mm-ddThh:mm:ssZ"。
    **取值范围：**
    不涉及。
    **默认取值:**
    不涉及。
  data.details.[N].description
    string    **参数解释：**
    collection的描述信息。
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
    "collections": [
      "test-collection"
    ]
  },
  "message": "list collection success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
