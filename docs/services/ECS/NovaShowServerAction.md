# NovaShowServerAction

查询弹性云服务器的某个请求行为。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/os-instance-actions/{{request_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --request_id
    required    string    path    请求ID
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaShowServerAction --cli-profile=profileName --project_id=value --request_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceAction.action
    string    行为动作。
  instanceAction.instance_uuid
    string    云服务器ID，UUID格式。
  instanceAction.message
    string    行为完成状态信息。
  instanceAction.project_id
    string    项目ID。
  instanceAction.request_id
    string    请求ID。
  instanceAction.start_time
    string    行为开始时间。
  instanceAction.user_id
    string    用户ID。
  instanceAction.events.[N].event
    string    行为动作名称。
  instanceAction.events.[N].finish_time
    string    事件结束时间。
  instanceAction.events.[N].result
    string    执行结果。
  instanceAction.events.[N].start_time
    string    事件开始时间。
  instanceAction.events.[N].traceback
    string    异常信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceAction": {
    "action": "create",
    "events": [
      {
        "event": "compute_build_and_run_instance",
        "finish_time": "2014-12-11T02:17:58.000000",
        "result": "Success",
        "start_time": "2014-12-11T02:17:50.000000",
        "traceback": null
      }
    ],
    "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
    "message": null,
    "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
    "request_id": "req-5a429946-c9cc-45cc-b5bd-68864209e5cc",
    "start_time": "2014-12-11T02:17:49.000000",
    "user_id": "752be40780484291a9cc7ae50fff3e6d"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
