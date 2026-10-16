# ListJobs

查询同一个request id下的任务。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --request_id
    optional    string    query    任务下发请求时响应的request_id。
    request_id和request_ids必须指定其中一个。request_id和request_ids同时指定的时候，以request_ids为准。
  --request_ids
    optional    string    query    任务下发请求时响应的多个request_id，用逗号分隔，最多不能超过20个。
    request_id和request_ids必须指定其中一个。request_id和request_ids同时指定的时候，以request_ids为准。
```

## 请求示例

1. 执行 `hcloud CPH ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "request_id": "value",
    "request_ids": "value"
  }
}
```

```bash
hcloud CPH ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  jobs.[N].phone_id
    string    云手机的唯一标识，云手机相关任务包含此字段。
  jobs.[N].server_id
    string    云手机服务器的唯一标识ID，云手机服务器相关任务包含此字段。
  jobs.[N].node_id
    string    （已废弃）云手机服务器的唯一标识ID，云手机服务含此字段。
  jobs.[N].job_id
    string    任务的唯一标识。
  jobs.[N].begin_time
    string    任务处理开始时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  jobs.[N].end_time
    string    任务处理结束时间，
    时间格式为UTC，YYYY-MM-DDTHH:MM:SSZ。
  jobs.[N].status
    integer    任务状态。
    - 1 ：运行中
    - 2 ： 成功
    - -1 ：失败
  jobs.[N].error_code
    string    任务错误码。
  jobs.[N].error_msg
    string    任务错误码说明。
  jobs.[N].execute_msg
    string    任务执行返回内容，最长1024个字节。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "begin_time": "2017-10-25T00:00:00Z",
      "end_time": "2017-10-25T00:00:30Z",
      "error_code": "CPS0005",
      "error_msg": "Phone not found.",
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "node_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "server_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "status": -1
    },
    {
      "begin_time": "2017-10-25T00:00:00Z",
      "end_time": "2017-10-25T00:00:32Z",
      "error_code": "",
      "error_msg": "",
      "job_id": "1564567b8bab40f34711234cb80d0456",
      "node_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "phone_id": "abc4567b8bab40ffb711234cb80d0abc",
      "server_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "status": 2
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
