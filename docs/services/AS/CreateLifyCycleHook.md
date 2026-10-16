# CreateLifyCycleHook

创建生命周期挂钩，可为伸缩组添加一个或多个生命周期挂钩，最多添加5个。添加生命周期挂钩后，当伸缩组进行伸缩活动时，实例将被生命周期挂钩挂起并置于等待状态（正在加入伸缩组或正在移出伸缩组），实例将保持此状态直至超时时间结束或者用户手动回调。用户能够在实例保持等待状态的时间段内执行自定义操作，例如，用户可以在新启动的实例上安装或配置软件，也可以在实例终止前从实例中下载日志文件。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`POST /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组标识。
  --lifecycle_hook_name
    required    string    body    生命周期挂钩名称(1-32个字符)，只能包含字母、数字、下划线或中划线。
  --lifecycle_hook_type
    required    string    body    生命周期挂钩类型。INSTANCE_TERMINATING。INSTANCE_LAUNCHING。INSTANCE_TERMINATING 类型的挂钩负责在实例终止时将实例挂起，INSTANCE_LAUNCHING 类型的挂钩则是在实例启动时将实例挂起。
  --notification_topic_urn
    required    string    body    SMN 服务中 Topic 的唯一的资源标识。为生命周期挂钩定义一个通知目标，当实例被生命周期挂钩挂起时向该通知目标发送消息。该消息包含实例的基本信息、用户自定义通知消息，以及可用于控制生命周期操作的令牌信息。
  --default_result
    optional    string    body    生命周期挂钩默认回调操作。默认情况下，到达超时时间后执行的操作。ABANDON；CONTINUE；如果实例正在启动，则 CONTINUE 表示用户自定义操作已成功，可将实例投入使用。否则，ABANDON 表示用户自定义操作未成功，终止实例，伸缩活动置为失败，重新创建新实例。如果实例正在终止，则 ABANDON 和 CONTINUE 都允许终止实例。不过，ABANDON 将停止其他生命周期挂钩，而 CONTINUE 将允许完成其他生命周期挂钩。该字段缺省时默认为 ABANDON。
  --default_timeout
    optional    integer    body    生命周期挂钩超时时间，取值范围60-86400，默认为3600，单位是秒。默认情况下，实例保持等待状态的时间。您可以延长超时时间，也可以在超时时间结束前进行 CONTINUE 或 ABANDON 操作。
  --notification_metadata
    optional    string    body    自定义通知消息，长度不超过256位，不能包含字符< > & ' ( )当配置了通知目标时，可向其发送用户自定义的通知内容。
```

## 请求示例

1. 执行 `hcloud AS CreateLifyCycleHook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS CreateLifyCycleHook --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "default_result": "value",
    "default_timeout": 1,
    "lifecycle_hook_name": "value",
    "lifecycle_hook_type": "value",
    "notification_metadata": "value",
    "notification_topic_urn": "value"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS CreateLifyCycleHook --cli-profile=profileName --cli-jsonInput=request.json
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
  "create_time": "2019-03-18T16:00:11Z",
  "default_result": "ABANDON",
  "default_timeout": 3600,
  "lifecycle_hook_name": "test-hook1",
  "lifecycle_hook_type": "INSTANCE_LAUNCHING",
  "notification_topic_name": "gsh",
  "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
