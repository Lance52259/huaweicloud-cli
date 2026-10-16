# ShowRecordingFileDownloadUrls

该接口用户查询指定会议录制文件下载链接。
> * 仅企业管理员权限的帐号才能查询录制文件的下载链接
> * 这个接口需要在华为云会议后台开通白名单后才能调用。请联系华为销售人员，并提供华为云会议企业ID


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/management/record/downloadurls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --X-Authorization-Type
    optional    string    header    标识是否为第三方portal过来的请求。
    > 该参数将废弃，请勿使用。
  --X-Site-Id
    optional    string    header    用于区分到哪个HCSO站点鉴权。
    > 该参数将废弃，请勿使用。
  --confUUID
    required    string    query    会议UUID(通过[[查询录制列表](https://support.huaweicloud.com/api-meeting/meeting_21_0048.html)](tag:hws)[[查询录制列表](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0048.html)](tag:hk)获取)。
  --limit
    optional    integer    query    查询数量。默认是20，最大500条。
  --offset
    optional    integer    query    查询偏移量。默认为0。
```

## 请求示例

1. 执行 `hcloud Meeting ShowRecordingFileDownloadUrls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ShowRecordingFileDownloadUrls --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "confUUID": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Meeting ShowRecordingFileDownloadUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  recordUrls.[N].confUuid
    string    会议UUID。
  recordUrls.[N].urls.[N].token
    string    下载鉴权token，下载文件时，使用该token鉴权。（一小时内有效，使用后立即失效）。
  recordUrls.[N].urls.[N].fileType
    string    文件类型。
    * Aux：辅流（会议中的共享画面；分辨率为720p）
    * Hd：高清（会议中的视频画面；分辨率和会议中视频画面的分辨率一致，1080p或者720p）
    * Sd：标清（会议中视频画面和共享画面的合成画面，视频画面是大画面，共享画面是小画面，共享画面布局在右下方；分辨率为4CIF）
    > 单个MP4文件大小不超过1GB。
  recordUrls.[N].urls.[N].url
    string    文件下载url，最大1000个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "recordUrls": [
    {
      "confUuid": "7206baf3595411eab96df9726995e579",
      "urls": [
        {
          "fileType": "Aux",
          "token": "177e1ba1230ad98b15b4df21d72ffa51",
          "url": "https://{vod_endpoint}/download/typeThree/video/resource/00037/00037ed2-351a-4741-8ce6-a2078f21ba6b/videoAux/0_0.mp4"
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMC.111070005",
  "error_msg": "CONF_DATA_NOT_FOUND"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MMC.118000001",
  "error_msg": "USER_TOKEN_AUTH_FAILED"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMC.11070003",
  "error_msg": "CONF_EXCEPTION"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
