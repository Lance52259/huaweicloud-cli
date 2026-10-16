# ListVideoScripts

该接口用于查询视频制作剧本列表。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-human-video-scripts`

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
  --limit
    optional    integer    query    每页显示的条目数量。
  --name
    optional    string    query    按名称模糊查询。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --script_catalog
    optional    string    query    剧本类型。默认查询VIDEO_DRAFT。
    * VIDEO_DRAFT：视频草稿。
    * SYSTEM_VIDEO_TEMPLET： 系统视频模板。
  --view_mode
    optional    string    query    横竖屏类型（内部参数，不对外开放）。默认值是LANDSCAPE。
    * LANDSCAPE：横屏。
    * VERTICAL：竖屏。
```

## 请求示例

1. 执行 `hcloud MetaStudio ListVideoScripts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListVideoScripts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "script_catalog": "value",
    "view_mode": "value"
  }
}
```

```bash
hcloud MetaStudio ListVideoScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    剧本总数。
  video_scripts.[N].script_id
    string    剧本ID。
  video_scripts.[N].script_name
    string    剧本名称。
  video_scripts.[N].script_description
    string    剧本描述。
  video_scripts.[N].model_asset_id
    string    数字人模型资产ID，可以从资产库中查询。
  video_scripts.[N].model_asset_type
    string    数字人模型类型。
    
    * HUMAN_MODEL_2D：分身数字人
  video_scripts.[N].script_cover_url
    string    剧本封面下载url。
  video_scripts.[N].script_type
    string    脚本类型，即视频制作的驱动方式。默认TEXT
    * TEXT: 文本驱动，即通过TTS合成语音
    * AUDIO: 语音驱动
  video_scripts.[N].text
    string    台词脚本。
  video_scripts.[N].create_time
    string    创建时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
  video_scripts.[N].update_time
    string    更新时间，格式遵循：RFC 3339 如"2021-01-10T08:43:17Z"。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "video_scripts": [
    {
      "create_time": "2022-11-30T06:59:55Z",
      "model_asset_id": "a5d295cdb345c11bd9f36bc22ced3a7a",
      "script_description": "课件",
      "script_id": "26f06524-4f75-4b3a-a853-b649a21aaf66",
      "script_name": "大自然的传说",
      "update_time": "2022-12-05T12:30:37Z"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
