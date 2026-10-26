# ListSystemLexicons

查询系统词典列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/aiguard/system-lexicons`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释：**
    语言
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    en-us
  --type
    optional    string    query    **参数解释：**
    词典类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud WAF ListSystemLexicons --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N].label
    string    词典编码
  items.[N].name
    string    词典名称
  items.[N].type
    string    词典类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "label": "GoalHijacking",
      "name": "Goal Hijacking",
      "type": "inject"
    },
    {
      "label": "RolePlayInstruction",
      "name": "Role Play Instruction",
      "type": "inject"
    }
  ],
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
