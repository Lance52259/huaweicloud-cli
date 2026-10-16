# ListDigitalHumanBusinessCard

该接口用于查询数字人名片制作任务列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-business-cards`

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
  --create_since
    optional    string    query    过滤创建时间>=输入时间的记录。
  --create_until
    optional    string    query    过滤创建时间<=输入时间的记录。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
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
  --video_asset_name
    optional    string    query    输出的视频资产名称。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListDigitalHumanBusinessCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListDigitalHumanBusinessCard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": "value",
    "create_until": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "state": "value",
    "video_asset_name": "value"
  }
}
```

```bash
hcloud MetaStudio ListDigitalHumanBusinessCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数字人名片制作任务总数。
  jobs.[N].job_id
    string    任务ID。
  jobs.[N].state
    string    任务的状态。
    * WAITING: 等待
    * PROCESSING: 处理中
    * SUCCEED: 成功
    * FAILED: 失败
    * CANCELED: 取消
    * BLOCK: 冻结
  jobs.[N].start_time
    string    数字人名片制作开始时间。
  jobs.[N].end_time
    string    数字人名片制作结束时间。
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
  jobs.[N].business_card_type
    string    数字人名片类型。
    * 2D_DIGITAL_HUMAN_CARD：分身数字人名片
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
