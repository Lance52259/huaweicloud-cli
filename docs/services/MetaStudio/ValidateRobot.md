# ValidateRobot

该接口用于校验应用。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/robot/validate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
    > 0：科大讯飞AIUI；1：华为云CBS；2：科大讯飞星火交互认知大模型；6：第三方语言模型；7：交互助手；8：奇妙问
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

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio ValidateRobot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ValidateRobot --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_type": 0,
    "huawei_ei_cbs": {
      "app_id": "e1f95ecf",
      "cbs_project_id": "string",
      "enable_hot_words": false,
      "region": 0,
      "sis_project_id": "string",
      "sis_region": 0
    },
    "iflytek_aiui_config": {
      "api_secret": "xxxxxxxxxx",
      "app_id": "e1f95ecf",
      "app_key": "xxxxxxxxxx",
      "is_production": true
    },
    "iflytek_spark": {
      "api_secret": "xxxxxxxxxx",
      "app_id": "e1f95ecf",
      "app_key": "xxxxxxxxxx",
      "is_production": true
    },
    "mobvoi_config": {
      "app_key": "xxxxxxxxxx",
      "app_secret": "xxxxxxxxxx",
      "enable_hot_words": false,
      "role_id": "xxxxxxxxxx",
      "sis_project_id": "string",
      "sis_region": 0
    },
    "third_party_model_config": {
      "app_id": "e1f95ecf",
      "app_key": "xxxxxxxxxx",
      "asr_account": "xxxxxxxxxx",
      "asr_secret": "xxxxxxxxxx",
      "asr_type": "EI_SIS",
      "chat_rounds": 1,
      "enable_hot_words": false,
      "is_stream": true,
      "llm_url": "https://xxx.xxx.xxx",
      "sis_project_id": "string",
      "sis_region": 0
    },
    "wise_brain_config": {
      "enable_hot_words": false,
      "role_id": "xxxxxxxxxx",
      "sis_project_id": "string",
      "sis_region": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio ValidateRobot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
