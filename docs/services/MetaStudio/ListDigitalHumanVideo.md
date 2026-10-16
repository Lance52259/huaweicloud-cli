# ListDigitalHumanVideo

该接口用于查询视频制作任务列表。可查询分身数字人视频制作列表，照片数字人视频制作列表等。
> - 默认查询最近一个月任务记录。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-videos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_name
    optional    string    query    输出视频资产名称。
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --fuzzy_query_field
    optional    array<string>    query    使用模糊查询的字段
  --job_id
    optional    string    query    任务ID。
  --job_ids
    optional    array<string>    query    批量查询的任务ID
  --job_type
    optional    string    query    任务类型。
    * 2D_DIGITAL_HUMAN_VIDEO: 分身数字人视频制作任务
    * PHOTO_DIGITAL_HUMAN_VIDEO: 照片数字人视频制作任务
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --script_id
    optional    string    query    剧本ID。
  --sort_dir
    optional    string    query    排序方式。
    * asc：升序
    * desc：降序
    
    默认asc升序。
  --sort_key
    optional    string    query    排序字段，支持的排序方式有：
    - 按创建时间排序：create_time
    - 按更新时间排序：update_time
    - 按资产排序：asset_order
  --state
    optional    string    query    任务状态，默认所有状态。
    
    可多个状态查询，使用英文逗号分隔。
    
    如state=CREATING,PUBLISHED
```

## 请求示例

1. 执行 `hcloud MetaStudio ListDigitalHumanVideo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListDigitalHumanVideo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_name": "value",
    "create_since": "value",
    "create_until": "value",
    "fuzzy_query_field": [
      "value1"
    ],
    "job_id": "value",
    "job_ids": [
      "value1"
    ],
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "script_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value"
  }
}
```

```bash
hcloud MetaStudio ListDigitalHumanVideo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    视频制作任务总数。
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].state
    string    任务的状态。
    * WAITING：等待
    * PROCESSING：处理中
    * SUCCEED：成功
    * FAILED：失败
    * CANCELED：取消
    * BLOCK: 冻结
  jobs.[N].job_type
    string    任务类型。
    * 2D_DIGITAL_HUMAN_VIDEO: 分身数字人视频制作任务
    * DIGITAL_HUMAN_PHOTO_VIDEO: 照片数字人视频制作任务
  jobs.[N].start_time
    string    数字人视频制作开始时间。
  jobs.[N].end_time
    string    数字人视频制作结束时间。
  jobs.[N].duration
    number    **参数解释**：
    数字人视频内容时长。
  jobs.[N].output_asset_config.asset_id
    string    输出视频资产ID。
  jobs.[N].output_asset_config.asset_name
    string    输出视频资产名称。
  jobs.[N].output_asset_config.cover_url
    string    视频封面URL。
  jobs.[N].output_asset_config.preview_video_url
    string    预览视频下载URL。URL有效期24小时。
    > * 分身数字人视频制作不支持预览。
  jobs.[N].error_info.error_code
    string    错误码。
  jobs.[N].error_info.error_msg
    string    错误描述。
  jobs.[N].create_time
    string    任务创建时间。
  jobs.[N].lastupdate_time
    string    任务更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "jobs": [
    {
      "create_time": "2022-11-30T06:59:56Z",
      "duration": 60,
      "end_time": "2022-01-18T16:30:36Z",
      "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "lastupdate_time": "2022-11-30T07:00:09Z",
      "output_asset_config": {
        "asset_id": "942e65a5fd219a2e01fb08d881cfadb9",
        "asset_name": "One Day",
        "cover_url": "https://{endpoint}/0d697589d98091f12f92c0073501cd79/942e65a5fd219a2e01fb08d881cfadb9/20d367508e62d3d4ad608cedbe81bd35.png?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1671241457\u0026Signature=zVGMVbI5ji9rr8epD1Cir5OGIRk%3D"
      },
      "start_time": "2022-01-18T16:29:36Z",
      "state": "SUCCEED"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "MSS.00000002",
  "error_msg": "Not Found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
