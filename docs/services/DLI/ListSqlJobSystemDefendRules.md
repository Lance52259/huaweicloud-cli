# ListSqlJobSystemDefendRules

该API用于获取系统预制SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-sys-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DLI ListSqlJobSystemDefendRules --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rules
    array    系统预制规则信息。
  rules.actions
    array    可执行的动作
  rules.category
    string    规则状态类型
  rules.desc
    string    规则描述
  rules.engines
    array    支持的引擎
  rules.no_limit
    boolean    规则是否有限制值
  rules.param
    string    -
  rules.param.defaultValue
    integer    阀值默认值
  rules.param.desc
    string    描述
  rules.param.max
    integer    阀值上限
  rules.param.min
    integer    阀值下限
  rules.rule_id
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
      "param": {
        "defaultValue": 20,
        "desc": "string",
        "max": 120,
        "min": 20
      },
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
