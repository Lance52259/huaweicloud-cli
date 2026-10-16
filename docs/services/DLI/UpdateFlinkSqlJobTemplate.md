# UpdateFlinkSqlJobTemplate

对DLI服务中已有的Flink作业模板进行更新。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    -
  --desc
    optional    string    body    模板描述，长度限制：0-2048个字符。
  --name
    optional    string    body    模板名称，长度限制：0-57个字符。
  --sql_body
    optional    string    body    Stream SQL语句，至少包含source，query，sink三个部分，长度限制：0-1024*1024个字符。
```

## 请求示例

1. 执行 `hcloud DLI UpdateFlinkSqlJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desc": "value",
    "name": "value",
    "sql_body": "value"
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "更新模板成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.1205",
  "error_msg": "待更新的模板不存在请选择已存在的模板"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
