# ParseSqlLimitRuleNew

解析SQL限流规则

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/sql-limiting/parse-sql-limit-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型
  --keep_operators
    required    boolean    body    是否保留操作符
  --original_sql
    required    string    body    原始SQL语句
  --type
    required    string    body    SQL类型
  --use_template
    required    boolean    body    是否校验SQL语句
```

## 请求示例

1. 执行 `hcloud DAS ParseSqlLimitRuleNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ParseSqlLimitRuleNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "keep_operators": true,
    "original_sql": "value",
    "type": "value",
    "use_template": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ParseSqlLimitRuleNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule
    string    SQL限流规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rule": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
