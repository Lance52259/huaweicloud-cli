# AttachCallbackInstanceLifeCycleHook

通过生命周期操作令牌或者通过实例ID和生命周期挂钩名称对伸缩实例指定的挂钩进行回调操作。如果在超时时间结束前已完成自定义操作，选择终止或继续完成生命周期操作。如果需要更多时间完成自定义操作，选择延长超时时间，实例保持等待状态的时间将增加1小时。只有实例的生命周期挂钩状态为 HANGING 时才可以进行回调操作。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/callback`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组标识。
  --lifecycle_action_result
    required    string    body    生命周期回调操作。ABANDON：终止。CONTINUE：继续。EXTEND：延长超时时间，每次延长1小时。
  --instance_id
    optional    string    body    实例ID。指定生命周期回调对象，当不传入lifecycle_action_key字段时，该字段为必选。
  --lifecycle_action_key
    optional    string    body    生命周期操作令牌，通过查询伸缩实例挂起信息接口获取。指定生命周期回调对象，当不传入instance_id字段时，该字段为必选。当该字段与instance_id字段都传入，优先使用该字段进行回调。
  --lifecycle_hook_name
    optional    string    body    生命周期挂钩名称。指定生命周期回调对象，当不传入lifecycle_action_key字段时，该字段为必选。
```

## 请求示例

1. 执行 `hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_id": "value",
    "lifecycle_action_key": "value",
    "lifecycle_action_result": "value",
    "lifecycle_hook_name": "value"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
