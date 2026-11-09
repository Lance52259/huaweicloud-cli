# ListSqlJobSystemDefendRules

该API用于获取系统预制SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-sys-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DLI ListSqlJobSystemDefendRules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rules.[N].actions.[N]
    array<string>    可执行的动作
  rules.[N].category
    string    规则状态类型
  rules.[N].desc
    string    规则描述
  rules.[N].engines.[N]
    array<string>    支持的引擎
  rules.[N].no_limit
    boolean    规则是否有限制值
  rules.[N].param.defaultValue
    integer    阀值默认值
  rules.[N].param.desc
    string    描述
  rules.[N].param.max
    integer    阀值上限
  rules.[N].param.min
    integer    阀值下限
  rules.[N].rule_id
    string    规则类型
  total_count
    integer    总个数。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "rules": [
    {
      "actions": "hint",
      "category": "static",
      "desc": "string",
      "engines": "spark",
      "no_limit": true,
      "param": "string",
      "rule_id": "static_0001"
    }
  ],
  "total_count": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
