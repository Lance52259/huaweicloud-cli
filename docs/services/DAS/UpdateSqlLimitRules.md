# UpdateSqlLimitRules

修改SQL限流规则。目前仅支持PostgreSQL数据库

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/sql-limit/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    body    数据库类型
  --sql_limit_rule.max_concurrency
    required    integer    body    最大并发数
  --sql_limit_rule_ids.[N]
    required    array<string>    body    SQL限流规则ID
  --database_name
    optional    string    body    数据库名（PostgreSQL必填）
  --sql_limit_rule.max_waiting
    optional    integer    body    最大等待时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS UpdateSqlLimitRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS UpdateSqlLimitRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_name": "string",
    "datastore_type": "PostgreSQL",
    "sql_limit_rule": {
      "max_concurrency": 0,
      "max_waiting": 0
    },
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS UpdateSqlLimitRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
