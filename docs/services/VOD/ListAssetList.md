# ListAssetList

查询媒资列表，列表中的每一条记录包含媒资的概要信息。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    optional    array<string>    query    媒资ID，最多同时查询10个。
  --category_id
    optional    integer    query    分类ID。
  --end_time
    optional    string    query    结束时间。
    
    格式为yyyymmddhhm mss。必须是与时区无关的UTC时间。
  --media_type
    optional    array<string>    query    音视频文件的格式，支持多格式查询，最多不超过20个。
    
    取值如下：
    - 视频文件格式：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG
    - 音频文件格式：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2
  --order
    optional    string    query    查询顺序，按createTime顺序还是倒序
  --page
    optional    integer    query    分页编号。
    
    默认值：0。
  --query_string
    optional    string    query    在媒资标题、 描述、分类名称中模糊查询的字符串。
  --size
    optional    integer    query    每页记录数。
    
    取值范围：[1,100]。
    
    默认值：10。
  --start_time
    optional    string    query    起始时间。
    
    格式为yyyymmddhhm mss。必须是与时区无关的UTC时间。
  --status
    optional    array<string>    query    媒资状态，同时查询多个状态的媒资。
    
    取值如下：
    - CREATING：上传中
    - FAILED：上传失败
    - CREATED：上传成功
    - PUBLISHED：已发布
    - TRANSCODING：转码中
    - TRANSCODE_SUCCEED：转码成功
    - TRANSCODE_FAILED：转码失败
    - THUMBNAILING：截图中
    - THUMBNAIL_SUCCEED：截图成功
    - THUMBNAIL_FAILED：截图失败
    - UN_REVIEW：未审核
    - REVIEWING：审核中
    - REVIEW_SUSPICIOUS ：审核不过，待人工复审
    - REVIEW_PASSED：审核通过
    - REVIEW_FAILED：审核任务失败
    - REVIEW_BLOCKED：已屏蔽
  --tags
    optional    string    query    媒资标签。 单个标签不超过16个字节， 最多不超过16 个标签。 多个用英文逗号分隔，UTF8编码。
```

## 请求示例

1. 执行 `hcloud VOD ListAssetList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ListAssetList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": [
      "value1"
    ],
    "category_id": 1,
    "end_time": "value",
    "media_type": [
      "value1"
    ],
    "order": "value",
    "page": 1,
    "query_string": "value",
    "size": 1,
    "start_time": "value",
    "status": [
      "value1"
    ],
    "tags": "value"
  }
}
```

```bash
hcloud VOD ListAssetList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    媒资总数
    
    > 暂只能统计2万个媒资，若您需要查询具体的媒资总数，请提交工单申请。
  assets.[N].asset_id
    string    媒资ID。
  assets.[N].title
    string    媒资标题。长度不超过128个字节，UTF-8编码。
  assets.[N].description
    string    媒资描述。长度不超过1024个字节。
  assets.[N].duration
    integer    媒资时长。
    
    单位：秒。
  assets.[N].duration_ms
    integer    视频时长，单位毫秒。
  assets.[N].size
    integer    媒资大小。
    
    单位：字节。
  assets.[N].original_url
    string    原始播放url。
  assets.[N].category
    string    媒资分类名称。
  assets.[N].covers.[N].cover_url
    string    封面文件的下载地址。
  assets.[N].create_time
    string    媒资创建时间。
    
    格式为yyyymmddhhmmss。必须是与时区无关的UTC时间。
  assets.[N].asset_status
    string    媒资状态。
    
    取值如下：
    - CREATING：上传中。
    - FAILED：上传失败。
    - CREATED：上传成功。
    - PUBLISHED：已发布。
    - DELETED：已删除。
  assets.[N].transcode_status
    string    转码状态。
    
    取值如下：
    - UN_TRANSCODE：未转码。
    - WAITING_TRANSCODE：待转码
    - TRANSCODING：转码中。
    - TRANSCODE_SUCCEED：转码成功。
    - TRANSCODE_FAILED：转码失败。
  assets.[N].thumbnail_status
    string    截图状态。
    
    取值如下：
    - UN_THUMBNAIL：未截图。
    - THUMBNAILING：截图中。
    - THUMBNAIL_SUCCEED：截图成功。
    - THUMBNAIL_FAILED：截图失败。
  assets.[N].review_status
    string    内容审核状态
    
    取值如下：
    - UN_REVIEW：未审核。
    - REVIEWING：审核中。
    - REVIEW_SUSPICIOUS：审核可疑，需要人工复审。
    - REVIEW_PASSED：审核通过。
    - REVIEW_FAILED：审核失败。
    - REVIEW_BLOCKED：已屏蔽。
  assets.[N].exec_desc
    string    媒资的任务执行描述汇总。
    
    示例：
    - asset_exec_desc: upload success，媒资任务执行描述信息。
    - transcode_exec_desc: transcode success，转码任务执行描述信息。
    - thumbnail_exec_desc: thumbnail failed，截图任务执行描述信息。
    - review_exec_desc: review pass，审核任务执行描述信息。
  assets.[N].media_type
    string    音视频文件的格式。
    
    取值如下：
    - 视频文件格式：MP4、TS、MOV、MXF、MPG、FLV、WMV、AVI、M4V、F4V、MPEG
    - 音频文件格式：MP3、OGG、WAV、WMA、APE、FLAC、AAC、AC3、MMF、AMR、M4A、M4R、WV、MP2
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assets": [
    {
      "asset_id": "67d1470893419bfcb9663103dd8a66ac",
      "asset_status": "PUBLISHED",
      "category": "其他",
      "covers": [
        {
          "cover_url": "https://355.cdn-vod.huaweicloud.com/asset/67d1470893419bfcb9663103dd8a66ac/cover/Cover0.jpg"
        }
      ],
      "create_time": "20190625020756",
      "duration": 60,
      "duration_ms": 60000,
      "exec_desc": "asset_exec_desc:Asset meta is\npublished;transcode_exec_desc:Transcode success;",
      "media_type": "MP4",
      "review_status": "UN_REVIEW",
      "size": 12881945,
      "thumbnail_status": "UN_THUMBNAIL",
      "title": "video.mp4",
      "transcode_status": "TRANSCODE_SUCCEED"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
