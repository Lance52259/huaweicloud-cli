# StartPipelineJob

提交管道作业到运行环境，实时接收数据源的数据并按用户定义的数据清洗逻辑对数据进行处理。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/pipelines/{{pipeline_id}}/start`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipeline_id
    required    string    path    管道ID
  --parallel
    optional    integer    query    运行管道的并发度
  --resume_savepoint
    optional    boolean    query    运行管道作业使用历史缓存数据
  --rtu
    optional    integer    query    运行管道的RTU个数
```

## 请求示例

1. 执行 `hcloud IoTAnalytics StartPipelineJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics StartPipelineJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  },
  "query": {
    "parallel": 1,
    "resume_savepoint": true,
    "rtu": 1
  }
}
```

```bash
hcloud IoTAnalytics StartPipelineJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipeline_id
    string    管道ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_id": "string"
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
