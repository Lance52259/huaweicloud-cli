# ListMissingIndexExportTasks

获取缺失索引导出任务列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-export-task-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --export_type
    required    string    query    导出类型，取值范围：missingindex（导出表数据）、missingindexscript（导出脚本）
  --cur_page
    optional    integer    query    当前页
  --per_page
    optional    integer    query    页大小
```

## 请求示例

1. 执行 `hcloud DAS ListMissingIndexExportTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListMissingIndexExportTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "export_type": "value",
    "per_page": 1
  }
}
```

```bash
hcloud DAS ListMissingIndexExportTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  task_list.[N].task_id
    integer    任务ID
  task_list.[N].instance_id
    string    实例ID
  task_list.[N].task_status
    integer    任务状态
  task_list.[N].create_at
    integer    创建时间
  task_list.[N].download_url
    string    下载地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
