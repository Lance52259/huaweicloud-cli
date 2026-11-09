# ParseSqlLimitRuleNew

解析SQL限流规则

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/sql-limiting/parse-sql-limit-rule`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ParseSqlLimitRuleNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ParseSqlLimitRuleNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "engine_type": "mysql",
    "keep_operators": false,
    "original_sql": "SELECT * FROM users WHERE id = 1",
    "type": "SELECT",
    "use_template": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ParseSqlLimitRuleNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
