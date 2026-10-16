# ShowResult

get the result of the code generation request.

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/aims/codemodelserver/code-generation/results`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --request_id
    required    string    query    the unique if of the request
```

## 请求示例

```bash
hcloud CloudIDE ShowResult --cli-profile=profileName --request_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_status
    string    An enumeration.
    - created
    - dispatched
    - completed
    - timeout
    - unknown
  tasks.[N].docker_id
    string    the docker_id
  tasks.[N].exception
    string    exception
  tasks.[N].generated_snippet
    string    the generated_snippet
  tasks.[N].language
    string    code language
  tasks.[N].model_id
    string    model_id
  tasks.[N].record_time
    string    record_time
  tasks.[N].request_id
    string    the unique id of request
  tasks.[N].snippet
    string    the snippet of code
  tasks.[N].start_time
    string    start_time
  tasks.[N].status
    string    status
  tasks.[N].task_id
    integer    task_id
  tasks.[N].time_consuming
    number    the time_consuming
  request_type
    string    the type of the request
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_status": "completed",
  "request_type": "function",
  "tasks": [
    {
      "docker_id": "02:55:ac:10:00:36",
      "exception": null,
      "generated_snippet": "",
      "language": "python",
      "model_id": "300M",
      "record_time": "2022-11-21T19:48:30",
      "request_id": "d980c2b5242eb97aa07a1f6645a6793a",
      "snippet": "def add(x, y):\n return x + y",
      "start_time": "2022-11-21T19:48:30",
      "status": "success",
      "task_id": 0,
      "time_consuming": 0.022447
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
