# UpdatePipelineJob

更新管道作业时，需要在URL中指定是更新哪一个作业，将在body中附带完整的作业信息。（管道作业详细配置，每个作业可选择不同的算子进行组合，各算子的使用方法详见：数据管道算子配置指南。） check参数表示是否需要对作业配置进行检查，若为false，则不检查，将作业保存为草稿；若为true，则对作业配置进行检查。当检查不通过时，将作业状态修改为草稿；检查通过时，将作业状态修改为就绪，并返回成功。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/pipelines/{{pipeline_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    管道ID
  --check
    optional    boolean    query    是否需要校验配置是否正确
  --{*}
    optional    object    body    管道作业详细配置，每个作业可选择不同的算子进行组合，各算子的使用方法详见：数据管道算子配置指南。
```

## 请求示例

1. 执行 `hcloud IoTAnalytics UpdatePipelineJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics UpdatePipelineJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "{*}": "value"
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  },
  "query": {
    "check": true
  }
}
```

```bash
hcloud IoTAnalytics UpdatePipelineJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_id
    string    管道ID
  pipeline_state
    string    管道状态
  status
    string    操作结果
  check_info.{*}
    object    管道错误详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_info": {
    "ak": "ak can not be null.",
    "parallelism": "parallelism must be greater than 0"
  },
  "pipeline_id": "string",
  "pipeline_state": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
