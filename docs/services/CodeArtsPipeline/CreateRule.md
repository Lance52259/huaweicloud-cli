# CreateRule

创建规则

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v2/{{domain_id}}/rules/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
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
  --layout_content
    required    string    body    **参数解释**：
    布局内容。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
    创建规则的类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Build。
    - Gate。
    - Deploy。
    - Test。
    - Normal。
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
    插件版本号。
    **约束限制**：
    必须是类似 x.xx.xx 的格式，其中：x 是 1 到 2 位的数字（范围 0 到 99）。xx 是点后跟随的数字部分，且每部分可以是 1 位或 2 位数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline CreateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreateRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "content": [
      {
        "can_modify_when_inherit": true,
        "group_name": "value",
        "properties": [
          {
            "is_valid": true,
            "key": "value",
            "name": "value",
            "operator": "value",
            "type": "value",
            "value": "value",
            "value_type": "value"
          }
        ]
      }
    ],
    "layout_content": "value",
    "name": "value",
    "plugin_id": "value",
    "plugin_name": "value",
    "plugin_version": "value",
    "type": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule_id": "2965ed53fe804115816b781ab20fef3c",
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
