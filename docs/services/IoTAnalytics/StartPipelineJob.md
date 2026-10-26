# StartPipelineJob

提交管道作业到运行环境，实时接收数据源的数据并按用户定义的数据清洗逻辑对数据进行处理。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/pipelines/{{pipeline_id}}/start`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IoTAnalytics StartPipelineJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics StartPipelineJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTAnalytics StartPipelineJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
