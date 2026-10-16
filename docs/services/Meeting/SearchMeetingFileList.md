# SearchMeetingFileList

用户查询自己的会议纪要列表。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/sss/meeting-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件。
```

## 请求示例

1. 执行 `hcloud Meeting SearchMeetingFileList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchMeetingFileList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchMeetingFileList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N]
    array<string>    会议纪要信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": {
    "creationTimestamp": 1592795500847,
    "fileCode": "31531e3de7904613a2364c9e1df1fe11",
    "fileId": "5",
    "fileName": "20200622_111136_meeting_record.White.cwb",
    "fileSize": 8044,
    "pdfFileId": "7",
    "pdfFileName": "20200622_111136_meeting_record.White.pdf",
    "pdfFileSize": 63787,
    "thumbnailFileId": "6",
    "thumbnailFileName": "20200622_111136_meeting_record.White.jpg",
    "thumbnailFileSize": 62816,
    "topic": "20200622_111136_meeting_record.White",
    "userId": "562ed8350ad5472a807ba41c22e77ae6"
  },
  "limit": 10,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
