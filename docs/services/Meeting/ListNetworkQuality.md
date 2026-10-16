# ListNetworkQuality

查询会场网络质量

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/cqs/media/qos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --confToken
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --conferenceid
    required    string    query    会议id
  --confuuid
    required    string    query    会议UUID，MMR房间ID
  --appid
    optional    string    query    会议的appId
  --users.[N].accessMediaType
    optional    string    body    用户接入媒体类型
  --users.[N].pid
    optional    string    body    用户pid
```

## 请求示例

1. 执行 `hcloud Meeting ListNetworkQuality --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ListNetworkQuality --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "users": [
      {
        "accessMediaType": "value",
        "pid": "value"
      }
    ]
  },
  "query": {
    "appid": "value",
    "conferenceid": "value",
    "confuuid": "value"
  }
}
```

```bash
hcloud Meeting ListNetworkQuality --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  returnCode
    integer    结果码
  returnDesc
    string    结果描述
  qosList.[N].participantID
    string    会场ID
  qosList.[N].netRate
    string    网络质量评级
  qosList.[N].bandWidthUp
    integer    上行总带宽(kbit/s)
  qosList.[N].bandWidthDown
    integer    下行总带宽(kbit/s)
  qosList.[N].lostPacketRateUp
    integer    上行丢包率（千分数）
  qosList.[N].lostPacketRateDown
    integer    下行丢包率（千分数）
  qosList.[N].delay
    integer    时延(ms)
  qosList.[N].videoQos.upList.[N].networkQuality
    string    网络质量评级
  qosList.[N].videoQos.upList.[N].codecType
    string    编解码类型
  qosList.[N].videoQos.upList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].videoQos.upList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].videoQos.upList.[N].delay
    integer    时延(ms)
  qosList.[N].videoQos.upList.[N].jitter
    integer    抖动(ms)
  qosList.[N].videoQos.upList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].videoQos.upList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].videoQos.upList.[N].frameRate
    integer    帧率
  qosList.[N].videoQos.upList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
  qosList.[N].videoQos.downList.[N].networkQuality
    string    网络质量评级
  qosList.[N].videoQos.downList.[N].codecType
    string    编解码类型
  qosList.[N].videoQos.downList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].videoQos.downList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].videoQos.downList.[N].delay
    integer    时延(ms)
  qosList.[N].videoQos.downList.[N].jitter
    integer    抖动(ms)
  qosList.[N].videoQos.downList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].videoQos.downList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].videoQos.downList.[N].frameRate
    integer    帧率
  qosList.[N].videoQos.downList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
  qosList.[N].audioQos.upList.[N].networkQuality
    string    网络质量评级
  qosList.[N].audioQos.upList.[N].codecType
    string    编解码类型
  qosList.[N].audioQos.upList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].audioQos.upList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].audioQos.upList.[N].delay
    integer    时延(ms)
  qosList.[N].audioQos.upList.[N].jitter
    integer    抖动(ms)
  qosList.[N].audioQos.upList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].audioQos.upList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].audioQos.upList.[N].frameRate
    integer    帧率
  qosList.[N].audioQos.upList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
  qosList.[N].audioQos.downList.[N].networkQuality
    string    网络质量评级
  qosList.[N].audioQos.downList.[N].codecType
    string    编解码类型
  qosList.[N].audioQos.downList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].audioQos.downList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].audioQos.downList.[N].delay
    integer    时延(ms)
  qosList.[N].audioQos.downList.[N].jitter
    integer    抖动(ms)
  qosList.[N].audioQos.downList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].audioQos.downList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].audioQos.downList.[N].frameRate
    integer    帧率
  qosList.[N].audioQos.downList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
  qosList.[N].auxQos.upList.[N].networkQuality
    string    网络质量评级
  qosList.[N].auxQos.upList.[N].codecType
    string    编解码类型
  qosList.[N].auxQos.upList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].auxQos.upList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].auxQos.upList.[N].delay
    integer    时延(ms)
  qosList.[N].auxQos.upList.[N].jitter
    integer    抖动(ms)
  qosList.[N].auxQos.upList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].auxQos.upList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].auxQos.upList.[N].frameRate
    integer    帧率
  qosList.[N].auxQos.upList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
  qosList.[N].auxQos.downList.[N].networkQuality
    string    网络质量评级
  qosList.[N].auxQos.downList.[N].codecType
    string    编解码类型
  qosList.[N].auxQos.downList.[N].bandWidth
    integer    带宽(kbit/s)
  qosList.[N].auxQos.downList.[N].lostPacketRate
    integer    丢包率（千分数）
  qosList.[N].auxQos.downList.[N].delay
    integer    时延(ms)
  qosList.[N].auxQos.downList.[N].jitter
    integer    抖动(ms)
  qosList.[N].auxQos.downList.[N].resolutionHeight
    integer    分辨率:高
  qosList.[N].auxQos.downList.[N].resolutionWidth
    integer    分辨率：宽
  qosList.[N].auxQos.downList.[N].frameRate
    integer    帧率
  qosList.[N].auxQos.downList.[N].codecUserId
    string    该媒体流编码会场ID，仅服务器向端侧发送方向涉及(视频)，如路径A-->服务器-->B，即B观看A，该媒体流的codec_user_id为A
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
