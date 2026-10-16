# SendCommand

发送命令

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/send-command`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    required    integer    path    设备ID
  --instance_id
    required    string    path    实例ID
  --command_id
    required    integer    body    命令ID，自动向下取整
  --is_sync
    required    boolean    body    命令是否同步 true-同步 false-异步 同步命令会将命令以MQTT消息发送给设备后等待设备的MQTT命令响应，收到响应后再回复响应（默认超时5秒），异步命令则以立即返回响应
  --service_id
    required    integer    body    服务ID，自动向下取整
  --requests.[N].parameter_name
    optional    string    body    请求参数名
  --requests.[N].parameter_value
    optional    string    body    请求参数值
```

## 请求示例

1. 执行 `hcloud ROMA SendCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA SendCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command_id": 1,
    "is_sync": true,
    "requests": [
      {
        "parameter_name": "value",
        "parameter_value": "value"
      }
    ],
    "service_id": 1
  },
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA SendCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
