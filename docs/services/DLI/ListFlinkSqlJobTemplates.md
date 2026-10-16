# ListFlinkSqlJobTemplates

查询Flink作业模板列表。当前只支持查询用户自定义模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/job-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回的数据条数。默认为10。
  --name
    optional    string    query    模板名字
  --offset
    optional    integer    query    作业偏移量。
  --order
    optional    string    query    查询结果排序，升序asc和降序desc两种可选，默认降序。
  --tags
    optional    string    query    -
```

## 请求示例

1. 执行 `hcloud DLI ListFlinkSqlJobTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListFlinkSqlJobTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DLI ListFlinkSqlJobTemplates --cli-profile=profileName --cli-jsonInput=request.json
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
  "message": "获取模板列表成功",
  "template_list": {
    "templates": [
      {
        "create_time": 1578748092000,
        "desc": "快速上手示例",
        "job_type": "flink_sql_job",
        "name": "updatetest",
        "sql_body": "select * from source_table",
        "template_id": 2,
        "update_time": 1578748092000
      },
      {
        "create_time": 1577951045000,
        "desc": "qwe",
        "job_type": "flink_sql_job",
        "name": "we",
        "sql_body": "",
        "template_id": 1,
        "update_time": 1577951045000
      }
    ],
    "total_count": 2
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.1206",
  "error_msg": "请求模板列表参数错误请使用正确的参数请求模板列表，offset和limit应不小于0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
