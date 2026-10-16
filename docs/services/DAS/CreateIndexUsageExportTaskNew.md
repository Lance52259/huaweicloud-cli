# CreateIndexUsageExportTaskNew

创建索引使用导出任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/index-usage/create-index-usage-export-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --bucket_name
    required    string    body    桶名
  --collect_time
    required    integer    body    采集时间
  --export_type
    required    string    body    导出类型。取值范围：missingindex（导出表数据）、missingindexscript（导出脚本）
  --conditions.[N].field
    optional    string    body    过滤字段
  --conditions.[N].max_value
    optional    number    body    最大值
  --conditions.[N].min_value
    optional    number    body    最小值
  --cur_page
    optional    integer    body    当前页
  --object_name
    optional    string    body    表名称
  --per_page
    optional    integer    body    页大小
  --sort_asc
    optional    boolean    body    排序是否升序
  --sort_field
    optional    string    body    排序字段
```

## 请求示例

1. 执行 `hcloud DAS CreateIndexUsageExportTaskNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS CreateIndexUsageExportTaskNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "collect_time": 1,
    "conditions": [
      {
        "field": "value",
        "max_value": 1,
        "min_value": 1
      }
    ],
    "cur_page": 1,
    "export_type": "value",
    "object_name": "value",
    "per_page": 1,
    "sort_asc": true,
    "sort_field": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateIndexUsageExportTaskNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    integer    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
