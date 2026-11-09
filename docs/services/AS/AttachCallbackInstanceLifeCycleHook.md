# AttachCallbackInstanceLifeCycleHook

通过生命周期操作令牌或者通过实例ID和生命周期挂钩名称对伸缩实例指定的挂钩进行回调操作。如果在超时时间结束前已完成自定义操作，选择终止或继续完成生命周期操作。如果需要更多时间完成自定义操作，选择延长超时时间，实例保持等待状态的时间将增加1小时。只有实例的生命周期挂钩状态为 HANGING 时才可以进行回调操作。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/callback`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_id": "string",
    "lifecycle_action_key": "23880867-6288-4470-98a8-f8bda096b6c4",
    "lifecycle_action_result": "ABANDON",
    "lifecycle_hook_name": "string"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
