# DeleteSqlFilterRule

删除SQL限流规则。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/sql-filter/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
  --sql_filter_rules.[N].node_id
    required    string    body    节点ID
  --sql_filter_rules.[N].rules.[N].patterns.[N]
    required    array<string>    body    SQL限流具体规则。
  --sql_filter_rules.[N].rules.[N].sql_type
    required    string    body    Sql限流类型。
    
    取值范围：
    - SELECT
    - UPDATE
    - DELETE
```

## 请求示例

1. 执行 `hcloud GaussDB DeleteSqlFilterRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB DeleteSqlFilterRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sql_filter_rules": [
      {
        "node_id": "value",
        "rules": [
          {
            "patterns": [
              {}
            ],
            "sql_type": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB DeleteSqlFilterRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    删除SQL限流规则任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "aef6a470-fb63-4d5b-b644-12ead7e019b3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
