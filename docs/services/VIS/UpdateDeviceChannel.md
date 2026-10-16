# UpdateDeviceChannel

该接口用于GB/T28181设备进行“视频邀约”和“取消邀约”，配置优先使用TCP传输的配置。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/devices/{{device_id}}/channels/{{channel_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --channel_id
    required    string    path    通道ID
  --device_id
    required    string    path    设备ID
  --state
    required    string    body    视频流状态。
    - ACTIVE：进行视频邀约。
    - STOPPED：断开视频。
    
    不区分大小写。
  --tcp_priority
    optional    string    body    是否优先使用TCP传输的配置。
    - TRUE：如果IPC设备支持TCP协议传输，通道进行视频邀约时优先使用TCP协议接入到VIS服务中。
    - FALSE：IPC设备通道进行视频邀约时优先使用UDP协议接入到VIS服务中。NVR设备通道暂时不支持配置相关配置。
    
    默认值FALSE。
```

## 请求示例

1. 执行 `hcloud VIS UpdateDeviceChannel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateDeviceChannel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "state": "value",
    "tcp_priority": "value"
  },
  "path": {
    "channel_id": "value",
    "device_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VIS UpdateDeviceChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0312",
  "error_msg": "The device is not successfully registered or is offline."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
