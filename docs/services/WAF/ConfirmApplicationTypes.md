# ConfirmApplicationTypes

按application规则类型获取内置规则类型

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/rules/application-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释：**
    分页查询的单页返回数量，控制每次请求返回的记录条数。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始位置，表示从第几条记录开始返回（从1开始计数）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    1
```

## 请求示例

```bash
hcloud WAF ConfirmApplicationTypes --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  items.[N]
    array<string>    类型名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    "fastjson"
  ],
  "total": 374
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
