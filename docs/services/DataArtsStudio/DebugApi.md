# DebugApi

调试API。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/service/apis/{{api_id}}/instances/{{instance_id}}/test`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --api_id
    required    string    path    api编号。
  --instance_id
    required    string    path    集群编号。
  --body
    optional    string    body    请求体
  --paras.page_num
    optional    string    body    page num
  --paras.page_size
    optional    string    body    page size
```

## 请求示例

1. 执行 `hcloud DataArtsStudio DebugApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio DebugApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "body": "value",
    "paras": {
      "page_num": "value",
      "page_size": "value"
    }
  },
  "path": {
    "api_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio DebugApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求编号
  url
    string    请求url
  result
    string    调试结果
  timeout
    integer    调试耗时
  success
    boolean    是否调试成功
  request_header.path
    string    请求路径
  request_header.user_agent
    string    代理（固定值）
  request_header.x_apig_mode
    string    请求方式（固定值）
  request_header.x_app_identity
    integer    识别编号（固定值）
  response_header.result_status
    string    是否成功
  response_header.content_length
    integer    内容大小
  response_header.connection
    string    连接状态
  response_header.cache_control
    string    缓存控制（固定值）
  response_header.content_type
    string    内容类型 （固定值）
  response_header.date
    string    日期
  response_header.x_request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_header": {
    "path": "GET /testApi/1 HTTP",
    "user_agent": "DLMDebugClient/1.0",
    "x_apig_mode": "DEBUG",
    "x_app_identity": 1
  },
  "request_id": "704742365000242752",
  "response_header": {
    "cache_control": "private",
    "connection": "keep-alive",
    "content_length": 2,
    "content_type": "application/json;charset=UTF-8",
    "date": "Tue Apr 28 17:14:37 GMT+08:00 2020",
    "result_status": "HTTP 200 Success",
    "x_request_id": "704742365000242752"
  },
  "result": "[]",
  "success": true,
  "timeout": 3826,
  "url": "/testApi/1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
