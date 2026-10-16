# CreateSubtitleFile

该接口用于创建分身数字人视频字幕文件任务。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/subtitle-files`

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
  --callback_config.auth_type
    optional    string    body    认证类型。
    * NONE。URL中自带认证。
    * MSS_A。HMACSHA256签名模式，在URL中追加参数:secret,time_stamp。取值方式：secret=hmac_sha256(key, URI（callback_url）+ time_stamp)&time_stamp=hex(timestamp)
  --callback_config.callback_url
    optional    string    body    回调URL。
    
    回调请求body为json格式，带参数如下：
    
    result: SUCCEED或FAILED
    
    asset_id: 资产ID
    
    job_id: 任务
  --callback_config.key
    optional    string    body    密钥Key
  --script_id
    optional    string    body    剧本ID。
  --sequence_no
    optional    integer    body    剧本序号。
     > * 剧本序号不填生成所有场景的字幕；如果需要生成单场景的字幕，需要填剧本序号。
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateSubtitleFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateSubtitleFile --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "callback_config": {
      "auth_type": "value",
      "callback_url": "value",
      "key": "value"
    },
    "script_id": "value",
    "sequence_no": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateSubtitleFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "26f06524-4f75-4b3a-a853-b649a21aaf66"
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
