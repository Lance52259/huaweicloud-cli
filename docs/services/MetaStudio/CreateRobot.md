# CreateRobot

该接口用于创建应用。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/robot`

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
  --app_type
    required    integer    body    对接第三方应用厂商类型。
    > 0：科大讯飞AIUI；1：华为云CBS；2：科大讯飞星火交互认知大模型；5：第三方驱动；6：第三方语言模型；7：交互助手；8：奇妙问
  --name
    required    string    body    应用名称。
  --enable_question_audit
    optional    boolean    body    提问文本审核开关
  --huawei_ei_cbs.app_id
    optional    string    body    CBS应用ID。
  --huawei_ei_cbs.cbs_project_id
    optional    string    body    CBS所在区域的projectId
  --huawei_ei_cbs.enable_hot_words
    optional    boolean    body    是否开启热词
  --huawei_ei_cbs.region
    optional    integer    body    CBS所在区域
  --huawei_ei_cbs.sis_project_id
    optional    string    body    SIS所在区域的projectId
  --huawei_ei_cbs.sis_region
    optional    integer    body    SIS所在区域
  --iflytek_aiui_config.api_secret
    optional    string    body    AIUI API密钥。
  --iflytek_aiui_config.app_id
    optional    string    body    AIUI应用ID。
  --iflytek_aiui_config.app_key
    optional    string    body    AIUI应用密钥。
  --iflytek_aiui_config.is_production
    optional    boolean    body    是否为正式环境
  --iflytek_spark.api_secret
    optional    string    body    星火大模型API密钥。
  --iflytek_spark.app_id
    optional    string    body    星火大模型应用ID。
  --iflytek_spark.app_key
    optional    string    body    星火大模型应用密钥。
  --iflytek_spark.is_production
    optional    boolean    body    是否为正式环境
  --language
    optional    string    body    智能交互语言
    * zh_CN：简体中文（已下线，请使用CN）
    * en_US：英语（已下线，请使用EN）
    * CN：中文
    * EN：英文
    * ESP：西班牙语（仅海外站点支持）
    * por：葡萄牙语（仅海外站点支持）
    * Arabic：阿拉伯语（仅海外站点支持）
    * Thai：泰语（仅海外站点支持）
    * fr：法语（仅海外站点支持）
  --mobvoi_config.app_key
    optional    string    body    奇妙问应用帐号。
  --mobvoi_config.app_secret
    optional    string    body    奇妙问应用Secret。
  --mobvoi_config.enable_hot_words
    optional    boolean    body    是否开启热词
  --mobvoi_config.role_id
    optional    string    body    奇妙问角色ID。
  --mobvoi_config.sis_project_id
    optional    string    body    SIS所在区域的projectId
  --mobvoi_config.sis_region
    optional    integer    body    SIS所在区域
  --robot_type
    optional    string    body    交互对接类型
    * LIVE:直播交互
    * CHAT:智能交互
  --room_id
    optional    string    body    智能交互对话房间ID。
  --tail_silence_time
    optional    integer    body    语音识别后端点静音时长默认500ms
  --third_party_model_config.app_id
    optional    string    body    第三方语言模型应用ID。
  --third_party_model_config.app_key
    optional    string    body    第三方语言模型应用密钥。
  --third_party_model_config.asr_account
    optional    string    body    ASR帐号（asr_type选择EI_SIS时不需要配置）。
  --third_party_model_config.asr_secret
    optional    string    body    ASR密钥（asr_type选择EI_SIS时不需要配置）。
  --third_party_model_config.asr_type
    optional    string    body    对接的ASR厂商类型
    * EI_SIS:华为云SIS（仅国内站点支持）
    * MOBVOI:出门问问（仅海外站点支持）
  --third_party_model_config.chat_rounds
    optional    integer    body    支持的多轮对话数量，取值大于1时，请求第三方语言模型时将携带历史对话信息。
  --third_party_model_config.enable_hot_words
    optional    boolean    body    是否开启热词（asr_type选择EI_SIS时生效）
  --third_party_model_config.is_stream
    optional    boolean    body    是否采用流式响应。
  --third_party_model_config.llm_url
    optional    string    body    第三方语言模型地址。
  --third_party_model_config.sis_project_id
    optional    string    body    SIS所在区域的projectId
  --third_party_model_config.sis_region
    optional    integer    body    SIS所在区域
  --wise_brain_config.enable_hot_words
    optional    boolean    body    是否开启热词
  --wise_brain_config.role_id
    optional    string    body    角色ID。
  --wise_brain_config.sis_project_id
    optional    string    body    SIS所在区域的projectId
  --wise_brain_config.sis_region
    optional    integer    body    SIS所在区域
```

## 请求示例

1. 执行 `hcloud MetaStudio CreateRobot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateRobot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_type": 1,
    "enable_question_audit": true,
    "huawei_ei_cbs": {
      "app_id": "value",
      "cbs_project_id": "value",
      "enable_hot_words": true,
      "region": 1,
      "sis_project_id": "value",
      "sis_region": 1
    },
    "iflytek_aiui_config": {
      "api_secret": "value",
      "app_id": "value",
      "app_key": "value",
      "is_production": true
    },
    "iflytek_spark": {
      "api_secret": "value",
      "app_id": "value",
      "app_key": "value",
      "is_production": true
    },
    "language": "value",
    "mobvoi_config": {
      "app_key": "value",
      "app_secret": "value",
      "enable_hot_words": true,
      "role_id": "value",
      "sis_project_id": "value",
      "sis_region": 1
    },
    "name": "value",
    "robot_type": "value",
    "room_id": "value",
    "tail_silence_time": 1,
    "third_party_model_config": {
      "app_id": "value",
      "app_key": "value",
      "asr_account": "value",
      "asr_secret": "value",
      "asr_type": "value",
      "chat_rounds": 1,
      "enable_hot_words": true,
      "is_stream": true,
      "llm_url": "value",
      "sis_project_id": "value",
      "sis_region": 1
    },
    "wise_brain_config": {
      "enable_hot_words": true,
      "role_id": "value",
      "sis_project_id": "value",
      "sis_region": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio CreateRobot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  robot_id
    string    应用ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "robot_id": "b3e2b1db10b34f45bff241b133142627"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
