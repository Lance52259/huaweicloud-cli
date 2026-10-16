# CreateScalingNotification

给弹性伸缩组配置通知功能。每调用一次该接口，伸缩组即配置一个通知主题及其通知场景，每个伸缩组最多可以增加5个主题。通知主题由用户事先在SMN创建并进行订阅，当通知主题对应的通知场景出现时，伸缩组会向用户的订阅终端发送通知。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`PUT /autoscaling-api/v1/{{project_id}}/scaling_notification/{{scaling_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组标识。
  --topic_scene.[N]
    required    array<string>    body    通知场景，有以下五种类型。SCALING_UP：扩容成功。SCALING_UP_FAIL：扩容失败。SCALING_DOWN：减容成功。SCALING_DOWN_FAIL：减容失败。SCALING_GROUP_ABNORMAL：伸缩组发生异常
  --topic_urn
    required    string    body    SMN服务中Topic的唯一的资源标识。
```

## 请求示例

1. 执行 `hcloud AS CreateScalingNotification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AS CreateScalingNotification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "topic_scene": [
      {}
    ],
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS CreateScalingNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic_urn
    string    SMN服务中Topic的唯一的资源标识。
  topic_scene.[N]
    array<string>    通知场景，有以下五种类型。SCALING_UP：扩容成功。SCALING_UP_FAIL：扩容失败。SCALING_DOWN：减容成功。SCALING_DOWN_FAIL：减容失败。SCALING_GROUP_ABNORMAL：伸缩组发生异常
  topic_name
    string    SMN服务中Topic的资源名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topic_name": "gsh",
  "topic_scene": [
    "SCALING_UP",
    "SCALING_DOWN",
    "SCALING_DOWN_FAIL",
    "SCALING_GROUP_ABNORMAL"
  ],
  "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
