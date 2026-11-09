# UpdateRule

更新规则

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`PUT /v2/{{domain_id}}/rules/{{rule_id}}/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --rule_id
    required    string    path    规则ID
  --content.[N].group_name
    required    string    body    **参数解释**：
    分组名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].key
    required    string    body    **参数解释**：
    属性键。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].name
    required    string    body    **参数解释**：
    展示名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].type
    required    string    body    **参数解释**：
    类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].value
    required    string    body    **参数解释**：
    属性值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].value_type
    required    string    body    **参数解释**：
    数据类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - float：数值型。
    - string：字符型。
    **默认取值**：
    不涉及。
  --name
    required    string    body    **参数解释**：
    规则名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --type
    required    string    body    **参数解释**：
    规则类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Build：构建。
    - Gate：代码检查。
    - Test：测试。
    **默认取值**：
    不涉及。
  --content.[N].can_modify_when_inherit
    optional    boolean    body    **参数解释**：
    继承后的子策略是否可以修改阈值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --content.[N].properties.[N].is_valid
    optional    boolean    body    **参数解释**：
    属性是否启用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：启用。
    - false：未启用。
    **默认取值**：
    false。
  --content.[N].properties.[N].operator
    optional    string    body    **参数解释**：
    比较运算符。
    **约束限制**：
    不涉及。
    **取值范围**：
    - ‘=’：等于。
    - ‘>’：大于。
    - ‘<’：小于。
    - ‘>=’：大于等于。
    - ‘<=’：小于等于。
    - ‘!=’：不等于。
    - ‘in’：包含其中。
    - ‘not in’：不被包含。
    **默认取值**：
    不涉及。
  --plugin_id
    optional    string    body    **参数解释**：
    扩展插件唯一ID。可以通过[查询插件版本详情](ShowPluginVersion.xml)接口，获取响应参数中unique_id。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --plugin_name
    optional    string    body    **参数解释**：
    扩展插件名称。
    **约束限制**：
    仅支持输入大小写英文字母、数字、'-'、'_'。
    **取值范围**：
    1到50位字符。
    **默认取值**：
    不涉及。
  --plugin_version
    optional    string    body    **参数解释**：
    扩展插件版本号。
    **约束限制**：
    仅支持输入大小写英文字母、数字、'-'、'_'。
    **取值范围**：
    1到50位字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline UpdateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdateRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": [
      {
        "can_modify_when_inherit": true,
        "group_name": "版本阈值配置",
        "properties": [
          {
            "is_valid": true,
            "key": "suggestion",
            "name": "建议",
            "operator": "=、\u003e、\u003c、\u003e=、\u003c=、!=、in、not in",
            "type": "judge | config",
            "value": 0,
            "value_type": "float | string"
          }
        ]
      }
    ],
    "name": "静态检查-check",
    "plugin_id": "6335a8d0xxxxxxxxecd9d53f84",
    "plugin_name": "findbugs",
    "plugin_version": "0.1.1",
    "type": "Build"
  },
  "path": {
    "domain_id": "value",
    "rule_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline UpdateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_id": "425eba0deaf04596a74cf7967d7fc04d",
  "status": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
