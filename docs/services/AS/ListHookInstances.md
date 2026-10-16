# ListHookInstances

添加生命周期挂钩后，当伸缩组进行伸缩活动时，实例将被挂钩挂起并置于等待状态，根据输入条件过滤查询弹性伸缩组中伸缩实例的挂起信息。可根据实例ID进行条件过滤查询。若不加过滤条件默认查询指定伸缩组内所有实例挂起信息。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID。
  --instance_id
    optional    string    query    伸缩实例ID。
```

## 请求示例

```bash
hcloud AS ListHookInstances --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_hanging_info.[N].lifecycle_hook_name
    string    生命周期挂钩名称。
  instance_hanging_info.[N].lifecycle_action_key
    string    生命周期操作令牌，用于指定生命周期回调对象。
  instance_hanging_info.[N].instance_id
    string    伸缩实例ID。
  instance_hanging_info.[N].scaling_group_id
    string    伸缩组ID。
  instance_hanging_info.[N].lifecycle_hook_status
    string    伸缩实例挂钩的挂起状态。HANGING：挂起。CONTINUE：继续。ABANDON：终止。
  instance_hanging_info.[N].timeout
    string    超时时间，遵循UTC时间，格式为：YYYY-MM-DDThh:mm:ssZZ。
  instance_hanging_info.[N].default_result
    string    生命周期挂钩默认回调操作。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_hanging_info": [
    {
      "default_result": "ABANDON",
      "instance_id": "b25c1589-c96c-465b-9fef-d06540d1945c",
      "lifecycle_action_key": "6ebe6e72-4b09-4adb-ae4a-a91dc0560069",
      "lifecycle_hook_name": "hook-test",
      "lifecycle_hook_status": "HANGING",
      "scaling_group_id": "e5d27f5c-dd76-4a61-b4bc-a67c5686719a",
      "timeout": "2016-11-15T06:43:41Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
