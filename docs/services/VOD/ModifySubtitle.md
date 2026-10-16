# ModifySubtitle

多字幕封装，仅支持 HLS VTT格式和HLS SRT格式

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/asset/subtitles`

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
    required    string    body    媒资ID
  --add_subtitles.[N].language
    optional    string    body    字幕语言
  --add_subtitles.[N].obs_info.bucket
    optional    string    body    OBS的bucket名称
  --add_subtitles.[N].obs_info.object
    optional    string    body    OBS对象路径
  --add_subtitles.[N].obs_info.region
    optional    string    body    桶所在区域
  --add_subtitles.[N].type
    optional    string    body    字幕类型，字幕封装当前仅支持VTT和SRT
  --default_language
    optional    string    body    字幕默认语言(字幕必须存在)
  --delete_mode
    optional    string    body    删除模式，不传默认取值为0
    
    取值如下：
    -0：表示删除字幕会清除历史产物携带的字幕信息
    -1：表示删除字幕不清除历史产物携带的字幕信息
  --delete_subtitles.[N].language
    optional    string    body    字幕语言
  --delete_subtitles.[N].type
    optional    string    body    字幕类型，字幕封装当前仅支持VTT和SRT
  --repackage_mode
    optional    string    body    外挂模式，不传默认取值为0
    
    取值如下：
    -0：表示添加的字幕会外挂上历史产物
    -1：表示添加的字幕不会外挂上历史产物
```

## 请求示例

1. 执行 `hcloud VOD ModifySubtitle --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD ModifySubtitle --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_subtitles": [
      {
        "language": "value",
        "obs_info": {
          "bucket": "value",
          "object": "value",
          "region": "value"
        },
        "type": "value"
      }
    ],
    "asset_id": "value",
    "default_language": "value",
    "delete_mode": "value",
    "delete_subtitles": [
      {
        "language": "value",
        "type": "value"
      }
    ],
    "repackage_mode": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD ModifySubtitle --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  asset_id
    string    媒资ID。
  thumbnail_task_id
    string    截图任务id，仅支持多截图场景会返回。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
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
