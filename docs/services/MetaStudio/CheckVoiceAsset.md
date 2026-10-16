# CheckVoiceAsset

该接口用于校验音色模型是否可用，模型可用返回模型信息，不可用返回具体不可用的原因

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/ttsc/check-voice-asset/{{voice_asset_id}}`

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
  --voice_asset_id
    required    string    path    音色资产id
```

## 请求示例

1. 执行 `hcloud MetaStudio CheckVoiceAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CheckVoiceAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "voice_asset_id": "value"
  }
}
```

```bash
hcloud MetaStudio CheckVoiceAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    资产ID。
  asset_name
    string    资产名称。
  asset_type
    string    资产类型。
    
    公共资产类型：
    * VOICE_MODEL：音色模型
  asset_state
    string    资产状态。
    * CREATING：资产创建中，主文件尚未上传
    * FAILED：主文件上传失败
    * UNACTIVED：主文件上传成功，资产未激活，资产不可用于其他业务（用户可更新状态）
    * ACTIVED：主文件上传成功，资产激活，资产可用于其他业务（用户可更新状态）
    * DELETING：资产删除中，资产不可用，资产可恢复
    * DELETED：资产文件已删除，资产不可用，资产不可恢复
    * BLOCK: 资产被冻结，资产不可用，不可查看文件。
  create_time
    string    资产创建时间。
  update_time
    string    资产更新时间。
  asset_extra_meta.voice_model_meta.sex
    string    音色性别。
    * UNKNOW：中性音色
    * MALE：男性音色
    * FEMALE：女性音色
    
    默认UNKNOW。
  asset_extra_meta.voice_model_meta.external_voice_meta.provider
    string    第三方TTS供应商类型。
    * XIMALAYA：喜马拉雅TTS
    * HUAWEI_EI：EI TTS
    * MOBVOI：出门问问TTS
  asset_extra_meta.voice_model_meta.external_voice_meta.mobvoi_voice_meta.speaker
    string    合成音频指定发音人
  asset_extra_meta.voice_model_meta.external_voice_meta.audiox_voice_meta.speaker
    string    合成音频指定发音人
  asset_extra_meta.voice_model_meta.language
    string    音色语言。
    * UNKNOW：未知
    * CN：中文
    * EN：英文
    * GER：德语
    * fr：法语
    * Kr：韩语
    * por：葡萄牙语
    * JPN：日语
    * Ita：意大利语
    * ESP：西班牙语
    * DBH：东北话
    * GT：港台
    * GXH：广西话
    * HBH：湖北话
    * SXH：陕西话
    * SCH：四川话
    * YY：粤语
    * Russian: 俄罗斯语
    * Filipino: 菲律宾语
    * Dutch: 荷兰语
    * Indonesian: 印尼语
    * Vietnamese: 越南语
    * Arabic: 阿拉伯语
    * Turkish: 土耳其语
    * Malay: 马来语
    * Thai: 泰语
    * Finnish: 芬兰语
    
    默认UNKNOW。
  asset_extra_meta.voice_model_meta.speed_ratio
    number    语速缩放比例
  asset_extra_meta.voice_model_meta.volume_ratio
    number    音量缩放比例
  files.[N].file_id
    string    文件ID。
  files.[N].file_name
    string    文件名创建文件时候不区分大小写，最大长度256，最小长度1。
  files.[N].file_md5
    string    文件内容MD5值，固定24位。
  files.[N].file_size
    integer    文件总的大小，最小1，最大5368709120。
  files.[N].file_type
    string    文件类型（默认提取文件后缀）。
  files.[N].asset_file_category
    string    文件在资产中的分类。每种资产类型包含的文件分类不同。
    * MAIN：主文件
    * COVER：封面文件
    * PAGE：内容页图片
    * SAMPLE：样例音频
    * OTHER：其他文件
    * WHOLE_MODEL：全模型
    * USER_MODIFIED_MODEL：用户上传模型
    > * 资产类型为SCENE、ANIMATION、VIDEO、IMAGE、MATERIAL时，包含MAIN、COVER和OTHER
    > * 资产类型为PPT时，包含MAIN、COVER、PAGE和OTHER
    > * 资产类型为HUMAN_MODEL时，包含MAIN、COVER和OTHER
    > * 资产类型为VOICE_MODEL时，包含MAIN、SAMPLE(样例音频文件)和OTHER
    > * 资产类型为HUMAN_MODEL_2D时，包含MAIN、COVER、SAMPLE(动作样例)和OTHER(遮罩文件)
    > * 资产类型为BUSINESS_CARD_TEMPLET时，包含MAIN和COVER(名片效果图)
  files.[N].download_url
    string    文件下载URL，有效期为24小时。
  files.[N].state
    string    文件状态枚举:
    * CREATING：文件上传中
    * CREATED：文件已上传（自动审核通过）
    * FAILED：文件上传失败
    * CANCELLED：文件上传已取消
    * DELETING：文件删除中
    * DELETED：文件已删除
    * UPLOADED：文件已上传（尚未审核）
    * REVIEW：人工审核（文件已上传）
  files.[N].reason
    string    审核失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
