# ShowHttpDetectResult

根据http探测发送返回的task_id查询探测结果。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/notifications/topics/{{topic_urn}}/detection/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    http探测任务id
  --topic_urn
    required    string    path    Topic的唯一的资源标识，可通过[查询主题列表](smn_api_51004.xml)获取该标识。
```

## 请求示例

```bash
hcloud SMN ShowHttpDetectResult --cli-profile=profileName --project_id=value --task_id=value --topic_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  detail.httpCode
    integer    探测终端返回的http返回码，0代表用户在黑名单无法发送，-1代表用户终端超过5秒未响应，-2代表队列已满，Http探测任务未执行。其他httpcode为终端实际返回值。
  detail.httpResponse
    string    终端探测响应体，如果httpCode为0，-1，-2, 2xx时响应体内容固定，由SMN定义。其余httpCode的响应体内容为终端返回内容。
  status
    integer    http探测任务状态，0代表执行成功，终端可用，1代表未执行，2代表执行失败，终端不可用
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "detail": {
    "httpCode": 200,
    "httpResponse": "Http endpoint is available."
  },
  "request_id": "e4bde8f67bd64402804011160c9f8772",
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
