# SendCommand

发送命令

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/link/instances/{{instance_id}}/devices/{{device_id}}/send-command`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA SendCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA SendCommand --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "command_id": 0,
    "is_sync": true,
    "requests": [
      {
        "parameter_name": "string",
        "parameter_value": "string"
      }
    ],
    "service_id": 0
  },
  "path": {
    "device_id": 1,
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA SendCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
