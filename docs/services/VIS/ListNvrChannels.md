# ListNvrChannels

此接口用于获取已经注册成功的NVR设备通道列表。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/devices/{{device_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --device_id
    required    string    path    设备ID
```

## 请求示例

```bash
hcloud VIS ListNvrChannels --cli-profile=profileName --project_id=value --device_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  channels_query
    string    设备通道更新状态。
    - IDEL：表示设备通道列表未进行更新，或者更新失败。
    - QUERYING：表示设备通道列表更新中。
    - QUERIED：表示设备通道列表更新成功。
  device_id
    string    设备ID。
  state
    string    设备状态。
  type
    string    设备类型。
  username
    string    设备注册时所使用的GB/T28181用户名。
  suffix
    string    视频流名称后缀。
  channels.[N].channel_id
    string    通道ID。
  channels.[N].stream_id
    string    通道关联的视频流ID。
  channels.[N].stream_name
    string    通道关联的视频流名称。
  channels.[N].suffix
    string    视频流名称后缀。
  channels.[N].invitation_status
    string    邀约状态。
    - UNREGISTERED：未注册。
    - ONLINE：未邀约。
    - INVITING：正在邀约。
    - INVITE_SUCCESS：邀约成功。
    - CANCELING：正在取消。
    - TEMPORARY_OFFLINE：暂时掉线。
    - OFFLINE：已下线。
  channels.[N].tcp_priority
    string    是否配置通道优先选择TCP协议传输。
    - TRUE：是。
    - FALSE：否。
    
    默认值FALSE。
  channels.[N].tcp_support
    string    通道是否支持TCP协议传输。取值范围如下。
    - TRUE：是。
    - FALSE：否。
    
    默认值FALSE。
  channels.[N].created_at
    string    通道注册时间，格式为：YYYY-MM-DDTHH:MM:SSZ（UTC时间）。
  channels.[N].updated_at
    string    通道更新时间，格式为：YYYY-MM-DDTHH:MM:SSZ（UTC时间）。
  description
    string    描述信息。
  created_at
    string    设备注册时间。
  updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "channels": [
    {
      "channel_id": "9217403129**********",
      "created_at": "2018-09-30T03:59:08Z",
      "invitation_status": "INVITE_SUCCESS",
      "stream_id": "stream-0P5g9fQ2",
      "stream_name": "channel_9217403129***************4031291324069792",
      "suffix": "aaa",
      "updated_at": "2018-09-30T03:59:08Z"
    }
  ],
  "channels_query": "IDEL",
  "created_at": "2018-09-30T03:59:08Z",
  "description": "description for device",
  "device_id": "912670424711***00026",
  "state": "ONLINE",
  "suffix": "aaa",
  "type": "NVR",
  "updated_at": "2018-09-30T03:59:08Z",
  "username": "0000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, offset should be in range [0, 100000]."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
