# DeleteSqlLimitRules

删除SQL限流规则。目前仅支持MySQL和PostgreSQL数据库

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    body    数据库类型
  --sql_limit_rule_ids.[N]
    required    array<string>    body    SQL限流规则ID
  --database_name
    optional    string    body    数据库名（PostgreSQL必填）
```

## 请求示例

1. 执行 `hcloud DAS DeleteSqlLimitRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS DeleteSqlLimitRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "datastore_type": "value",
    "sql_limit_rule_ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS DeleteSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
