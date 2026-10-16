# ListLifeCycleHooks

根据伸缩组ID查询生命周期挂钩列表。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组标识。
```

## 请求示例

```bash
hcloud AS ListLifeCycleHooks --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  lifecycle_hooks.[N].lifecycle_hook_name
    string    生命周期挂钩名称。
  lifecycle_hooks.[N].lifecycle_hook_type
    string    生命周期挂钩类型。INSTANCE_TERMINATING；INSTANCE_LAUNCHING。
  lifecycle_hooks.[N].default_result
    string    生命周期挂钩默认回调操作。ABANDON;CONTINUE。
  lifecycle_hooks.[N].default_timeout
    integer    生命周期挂钩超时时间，单位秒。
  lifecycle_hooks.[N].notification_topic_urn
    string    SMN服务中Topic的唯一的资源标识。
  lifecycle_hooks.[N].notification_topic_name
    string    SMN服务中Topic的资源名称。
  lifecycle_hooks.[N].notification_metadata
    string    自定义通知消息。
  lifecycle_hooks.[N].create_time
    string    创建生命周期挂钩时间，遵循UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "lifecycle_hooks": [
    {
      "create_time": "2016-11-18T04:01:34Z",
      "default_result": "ABANDON",
      "default_timeout": 3600,
      "lifecycle_hook_name": "test-hook1",
      "lifecycle_hook_type": "INSTANCE_LAUNCHING",
      "notification_topic_name": "gsh",
      "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
    },
    {
      "create_time": "2016-11-17T04:00:34Z",
      "default_result": "CONTINUE",
      "default_timeout": 300,
      "lifecycle_hook_name": "test-hook2",
      "lifecycle_hook_type": "INSTANCE_TERMINATING",
      "notification_topic_name": "test",
      "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:test"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
