# ListScalingNotifications

根据伸缩组ID查询指定弹性伸缩组的通知列表。

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/v1/{{project_id}}/scaling_notification/{{scaling_group_id}}`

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
hcloud AS ListScalingNotifications --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topics.[N].topic_urn
    string    SMN服务中Topic的唯一的资源标识。
  topics.[N].topic_scene.[N]
    array<string>    通知场景，有以下五种类型。SCALING_UP：扩容成功。SCALING_UP_FAIL：扩容失败。SCALING_DOWN：减容成功。SCALING_DOWN_FAIL：减容失败。SCALING_GROUP_ABNORMAL：伸缩组发生异常
  topics.[N].topic_name
    string    SMN服务中Topic的资源名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "topics": [
    {
      "topic_name": "gsh",
      "topic_scene": [
        "SCALING_UP",
        "SCALING_UP_FAIL",
        "SCALING_DOWN",
        "SCALING_DOWN_FAIL",
        "SCALING_GROUP_ABNORMAL"
      ],
      "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
    },
    {
      "topic_name": "asdf",
      "topic_scene": [
        "SCALING_UP",
        "SCALING_UP_FAIL"
      ],
      "topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:asdf"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
