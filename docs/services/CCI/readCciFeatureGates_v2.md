# readCciFeatureGates

该API用于查询特性开关的详细信息。

- 云服务：CCI（CCI）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/feature-gates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCI readCciFeatureGates/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].deprecated
    boolean    Deprecated means the feature will be deprecated. Default doed not return this field. If the feature is about to deprecated, return true.
  [N].description
    string    The description of feature.
  [N].feature
    string    Feature name.
  [N].type
    string    Types of feature values, including "boolean", "int", "list", "string".
  [N].value
    string    Feature value.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "description": "List of resources to be sold.",
    "feature": "sale_policy_list",
    "type": "list",
    "value": "[\"general-computing\"]"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
