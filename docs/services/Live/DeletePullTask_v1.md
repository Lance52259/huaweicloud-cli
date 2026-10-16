# DeletePullTask

停止并删除直播拉流转推任务。

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/pull/stream/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --task_id
    required    string    query    任务id
  --region
    optional    string    query    任务执行区域
```

## 请求示例

1. 执行 `hcloud Live DeletePullTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live DeletePullTask/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "region": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud Live DeletePullTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务id
  request_id
    string    请求id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd",
  "task_id": "7864b3dc-e92f-42db-a754-08e627b6d8dd"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal",
  "request_id": "85968475-e92f-42db-a754-08e627b6d8dd"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
