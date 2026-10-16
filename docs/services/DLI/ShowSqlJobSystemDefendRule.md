# ShowSqlJobSystemDefendRule

该API用于获取系统预制SQL拦截规则。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sql-defend-sys-rules/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    path    系统规则唯一标识。
```

## 请求示例

```bash
hcloud DLI ShowSqlJobSystemDefendRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  actions
    array    可执行的动作
  category
    string    规则状态类型
  desc
    string    规则描述
  engines
    array    支持的引擎
  no_limit
    boolean    规则是否有限制值
  param
    string    -
  param.defaultValue
    integer    阀值默认值
  param.desc
    string    描述
  param.max
    integer    阀值上限
  param.min
    integer    阀值下限
  rule_id
    string    规则类型
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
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
