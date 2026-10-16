# RunCreateVideoModerationJob

创建视频内容审核作业，创建成功会将作业ID返回给用户

- 云服务：Moderation（Moderation）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/moderation/video/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --data.url
    required    string    body    视频url地址
  --audio_categories.[N]
    optional    array<string>    body    视频中音频需要检测的风险类型，不传或为空时表示不审核音频维度。
    politics: 涉政检测
    porn：涉黄检测
    ad: 广告检测
    moan: 娇喘检测
    abuse: 辱骂检测
  --biz_type
    optional    string    body    用户在控制台界面创建的biz_type名称，如果请求参数中传了biz_type则优先使用biz_type；如果用户没传biz_type则event_type和image_categories必须传。
  --callback
    optional    string    body    回调http接口：当该字段非空时，服务将根据该字段回调通知用户审核结果。
  --data.frame_interval
    optional    integer    body    截帧频率间隔，单位为秒，取值范围为1~60s；若不传递默认5s截帧一次
  --data.language
    optional    string    body    支持的语言，默认为zh
    zh：中文
  --event_type
    optional    string    body    事件类型，可选值如下：
    default：默认事件
  --image_categories.[N]
    optional    array<string>    body    视频中画面需要检测的风险类型，列表不能为空。
    terrorism：涉政暴恐内容的检测
    porn：鉴黄内容的检测
    politics：政治敏感人物内容的检测
    image_text：图文违规内容的检测（检测图片中出现的广告、色情、暴恐、涉政的文字违规内容以及二维码内容）
  --seed
    optional    string    body    用于回调通知时校验请求由华为云内容安全服务发起，由您自定义。随机字符串，由英文字母、数字、下划线组成，不超过64个字符。
    说明：当seed非空时，headers中将包含X-Auth-Signature字段，字段的值使用HmacSHA256算法生成，待加密字符串由create_time、job_id、request_id、seed按照顺序拼接而成，密钥为seed。
```

## 请求示例

1. 执行 `hcloud Moderation RunCreateVideoModerationJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Moderation RunCreateVideoModerationJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "audio_categories": [
      {}
    ],
    "biz_type": "value",
    "callback": "value",
    "data": {
      "frame_interval": 1,
      "language": "value",
      "url": "value"
    },
    "event_type": "value",
    "image_categories": [
      {}
    ],
    "seed": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Moderation RunCreateVideoModerationJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的唯⼀标识，⽤于问题排查，建议保存。
  job_id
    string    作业唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "01661356800_7c0fe871f80543358917e4faebca4a48",
  "request_id": "07490f57ac5e034c077ab25b5f9e1da5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0401",
  "error_msg": "The input parameter event_type is incorrect."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
