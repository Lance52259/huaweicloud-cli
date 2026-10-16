# DeleteEntities

在指定的collection中删除一个或多个Entity。

- 云服务：DWR（DWR）
- 接口版本：v1
- 请求方式：`POST /v1/entities/delete`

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
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud DWR DeleteEntities/v1 --cli-profile=profileName --collection_name=value --filter=value --store_name=value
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
  "message": "delete entities success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "LMS.00004006",
  "message": "IllegalFilter : the number of condition expressions exceeds the upper limit, or the syntax is incorrect."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
