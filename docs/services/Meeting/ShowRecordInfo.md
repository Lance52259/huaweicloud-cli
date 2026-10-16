# ShowRecordInfo

查询单会议录制文件信息

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/mmc/rlm/record/info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    会控Token，通过[[获取会控token](https://support.huaweicloud.com/api-meeting/meeting_21_0027.html)](tag:hws)[[获取会控token](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0027.html)](tag:hk)接口获得。
  --confUUID
    required    string    body    会议uuid
  --segmentLimit
    optional    integer    body    录制段落查询数量
  --segmentOffset
    optional    integer    body    录制段落查询偏移量
```

## 请求示例

1. 执行 `hcloud Meeting ShowRecordInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ShowRecordInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "confUUID": "value",
    "segmentLimit": 1,
    "segmentOffset": 1
  }
}
```

```bash
hcloud Meeting ShowRecordInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    结果码
  message
    string    结果描述
  data.subject
    string    会议主题
  data.beginTime
    string    会议录制开始时间
  data.segmentOffset
    integer    录制段落查询偏移量
  data.segmentLimit
    integer    录制段落查询数量
  data.segmentCount
    integer    录制段落总数
  data.segmentList.[N].manualOrder
    integer    录制人工分段序号，每次启动录制，生成一个分段
  data.segmentList.[N].segmentOrder
    integer    录制片段内的文件自动切片序号（每次启动录制后，每三小时一个分片文件，多次人工启动重新从1开始）
  data.segmentList.[N].segmentSize
    string    录制分段总文件大小（字节）
  data.segmentList.[N].fileList.[N].recordType
    string    会议录制类型，取值范围见数据结构RecordType：AUDIO 纯音频录制，SPEAKER_VIDEO 演讲者视图，SHARE_VIDEO共享屏幕，SPEAKER_SHARE_VIDEO 含演讲者视图的共享屏幕
  data.segmentList.[N].fileList.[N].beginTime
    integer    录制文件开始时间
  data.segmentList.[N].fileList.[N].endTime
    integer    录制文件结束时间
  data.segmentList.[N].fileList.[N].duration
    integer    录制文件时长(秒)
  data.segmentList.[N].fileList.[N].fileSize
    integer    文件大小(字节数)
  data.segmentList.[N].fileList.[N].sha256
    string    文件hash校验码(SHA256)，64个字符
  data.segmentList.[N].fileList.[N].playUrl
    string    录制文件播放地址，有效期1小时
  data.segmentList.[N].fileList.[N].downloadUrl
    string    录制文件下载地址，有效期1小时
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "string",
  "data": {
    "beginTime": "string",
    "segmentCount": 0,
    "segmentLimit": 0,
    "segmentList": [
      {
        "fileList": [
          {
            "beginTime": 0,
            "downloadUrl": "string",
            "duration": 0,
            "endTime": 0,
            "fileSize": 0,
            "playUrl": "string",
            "recordType": "string",
            "sha256": "string"
          }
        ],
        "manualOrder": 0,
        "segmentOrder": 0,
        "segmentSize": "string"
      }
    ],
    "segmentOffset": 0,
    "subject": "string"
  },
  "message": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
