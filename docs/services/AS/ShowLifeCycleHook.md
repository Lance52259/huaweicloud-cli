# ShowLifeCycleHook

根据伸缩组ID及生命周期挂钩名称查询指定的生命周期挂钩详情。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}/{{lifecycle_hook_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lifecycle_hook_name
    required    string    path    生命周期挂钩标识。
  --scaling_group_id
    required    string    path    伸缩组标识。
```

## 请求示例

```bash
hcloud AS ShowLifeCycleHook --cli-profile=profileName --project_id=value --lifecycle_hook_name=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lifecycle_hook_name
    string    生命周期挂钩名称。
  lifecycle_hook_type
    string    生命周期挂钩类型。INSTANCE_TERMINATING;INSTANCE_LAUNCHING
  default_result
    string    生命周期挂钩默认回调操作。ABANDON;CONTINUE
  default_timeout
    integer    生命周期挂钩超时时间，单位秒。
  notification_topic_urn
    string    SMN服务中Topic的唯一的资源标识。
  notification_topic_name
    string    SMN服务中Topic的资源名称。
  notification_metadata
    string    自定义通知消息。
  create_time
    string    生命周期挂钩创建时间，遵循UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2016-11-18T04:01:34Z",
  "default_result": "CONTINUE",
  "default_timeout": 3600,
  "lifecycle_hook_name": "test-hook1",
  "lifecycle_hook_type": "INSTANCE_LAUNCHING",
  "notification_topic_name": "gsh",
  "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
