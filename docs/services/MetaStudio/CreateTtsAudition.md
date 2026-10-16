# CreateTtsAudition

该接口用于创建生成播报内容的语音试听文件任务。

[第三方音色试听需要收费，收费标准参考：https://marketplace.huaweicloud.com/product/OFFI919400645308506112#productid=OFFI919400645308506112](tag:hc)

[第三方音色试听需要收费，收费标准参考：https://marketplace.huaweicloud.com/intl/contents/939bf377-3005-472b-a4e2-383911e6102f](tag:hk)

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ttsc/audition`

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
  --emotion
    required    string    body    音色ID，获取方式详见[获取音色ID](metastudio_02_0054.xml)。
  --text
    required    string    body    待合成文本。
  --business_type
    optional    string    body    业务场景，多个入口调用试听接口时的业务场景
  --channels
    optional    integer    body    声道。（单声道|双声道）
    默认值1，最小值1，最大值2。
  --is_vocabulary_config_enable
    optional    boolean    body    是否应用当前租户的读法配置
  --pitch
    optional    integer    body    音高。
  --speed
    optional    integer    body    语速。
    * 当取值为“100”时，表示一个成年人正常的语速，约为250字/分钟。
    * 50表示0.5倍语速，100表示正常语速，200表示2倍语速。
  --style
    optional    string    body    风格情感
  --tts_text
    optional    string    body    发送给tts的待合成文本。
  --volume
    optional    integer    body    音量。
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateTtsAudition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateTtsAudition --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_type": "value",
    "channels": 1,
    "emotion": "value",
    "is_vocabulary_config_enable": true,
    "pitch": 1,
    "speed": 1,
    "style": "value",
    "text": "value",
    "tts_text": "value",
    "volume": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateTtsAudition --cli-profile=profileName --cli-jsonInput=request.json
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
