# ListStreamsAddresses

此接口用于获取指定视频流的地址。该地址用于进行视频流推流或者拉流。
- 实时视频流，可以通过该接口返回的pull_flow_address参数值获取视频流地址。
- 如果编码格式是H264、H265，均可通过该接口返回的hls_pull_flow_address和pull_flow_address获取视频流地址。
- 对于RTMP类型的视频流，该接口可以获取到推流地址（对应push_flow_address参数值），通过该地址，可以将视频流推到VIS中。

当因网络或其它原因，导致视频流中断后自动恢复时，推流地址或拉流地址可能发生变化。请重新调用该接口，并尝试使用新的推流地址再次进行推流。在灾备场景下，拉流地址可能会发生变化，导致已获取的相应地址无效，请重新调用该接口获取新的地址。

为防止接入视频被泄露和盗链，获取的拉流地址中包含防盗链，防盗链的有效期默认为24小时（后续将支持自定义防盗链有效期）。为避免因防盗链超过有效期导致接入视频无法播放，请您在有效期内重新调用该接口获取新的防盗链地址。


- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/streams/{{stream_name}}/endpoint`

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
  --stream_name
    required    string    path    视频流名称
  --expire_time
    optional    integer    query    获取的视频流拉流地址的有效时间，设置范围为[600,604800]，单位：秒。建议设置为8小时以内。
    
    默认值24小时。
```

## 请求示例

1. 执行 `hcloud VIS ListStreamsAddresses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListStreamsAddresses --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "stream_name": "value"
  },
  "query": {
    "expire_time": 1
  }
}
```

```bash
hcloud VIS ListStreamsAddresses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pull_flow_address
    string    拉流地址，视频流编码格式为H264和H265均会返回该字段。如果视频流的共享类型为PRIVATE（非共享），拉流时必须在请求头中添加X-Auth-Token，值为创建视频流的用户的token。
  push_flow_protocol
    string    只有RTMP类型的流，该字段才有实际参考意义，代表推流协议。
  push_flow_address
    string    只有RTMP类型的流，该字段才有实际参考意义，代表推流地址。
  hls_pull_flow_address
    string    HLS（HTTP Live Streaming）拉流地址，视频编码格式为H265和H264均会返回HLS拉流地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hls_pull_flow_address": "https://vps-cn-north-7-cloud.hwcloudvis.com/mss-stable-work001/hls/xxxxn.m3u8?project_id=aecdc9b7********9fbc5b04f1d9b525\u0026key=8930f********15cd409b1b8fbe9b8cb\u0026t=1629790048",
  "pull_flow_address": "https://vps-cn-north-7-cloud.hwcloudvis.com/mss-stable-work001/live?app=vis\u0026stream=xxxxn\u0026project_id=aecdc9b7********9fbc5b04f1d9b525\u0026key=8930f********15cd409b1b8fbe9b8cb\u0026t=1629790048",
  "push_flow_address": "100.95.***.222",
  "push_flow_protocol": "HTTP-FLV"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0204",
  "error_msg": "Stream is not activated successfully, please retry. Can not get endpoint."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
