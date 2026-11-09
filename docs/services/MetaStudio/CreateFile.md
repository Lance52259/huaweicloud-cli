# CreateFile

该接口用于创建文件并获取上传URL。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/files`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_file_category
    required    string    body    **参数解释**：
    文件在资产中的分类。每种资产类型包含的文件分类不同。
    * MAIN：主文件
    * COVER：封面文件
    * PAGE：PPT内容页图片文件
    * SAMPLE：样例音频或样例动作文件
    * OTHER：其他文件
    * TEMPORARY：临时文件夹（用于文件替换时上传新文件）
    * PACKAGE：打包后的资产文件
    > * 资产类型为PPT时，包含MAIN、COVER、PAGE和OTHER
    > * 资产类型为VOICE_MODEL时，包含MAIN、SAMPLE(样例音频文件)和OTHER
    > * 资产类型为HUMAN_MODEL_2D时，包含MAIN、COVER、SAMPLE(动作样例)和OTHER
    > * 资产类型为BUSINESS_CARD_TEMPLET时，包含MAIN和COVER(名片效果图)
    > * 资产类型为IMAGE时，包含MAIN
    > * 资产类型为VIDEO时，包含MAIN、COVER
    
    **约束限制**：
    一个资产中MAIN文件只有一个，且必须有一个
    **取值范围**：
    字符长度1-128位。
    **默认取值**：
    不涉及
  --asset_id
    required    string    body    **参数解释**：
    本平台资产ID。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位。
    **默认取值**：
    不涉及
  --file_md5
    required    string    body    **参数解释**：
    文件内容MD5值。按照RFC 1864标准计算出消息体的MD5摘要字符串，即消息体128-bit MD5值经过base64编码后得到的字符串。
    md5值获取详情请参考[使用Java代码生成文件内容的MD5值](metastudio_02_0052.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度24位。
    **默认取值**：
    不涉及
  --file_name
    required    string    body    **参数解释**：
    文件名。
    **约束限制**：
    不区分大小写。
    **取值范围**：
    字符长度1-256位。
    **默认取值**：
    不涉及
  --file_size
    required    integer    body    **参数解释**：
    文件总的大小。
    **约束限制**：
    最大支持5GB
    
    **默认取值**：
    不涉及
  --file_type
    required    string    body    **参数解释**：
    文件类型
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位。
    **默认取值**：
    默认提取文件后缀。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MetaStudio CreateFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio CreateFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_file_category": "COVER",
    "asset_id": "8cb2f48a2cb006154794741933421100",
    "file_md5": "E0IDqxXnAWKK8NUlfiZ8Mw==",
    "file_name": "a.jpg",
    "file_size": 1024,
    "file_type": "jpg"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MetaStudio CreateFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_id
    string    文件ID。
  upload_url
    string    文件上传地址，有效期为24小时。
    > * [调用OBS的[“PUT上传”](https://support.huaweicloud.com/api-obs/obs_04_0080.html)接口上传文件。](tag:hc)
    > * [调用OBS的[“PUT上传”](https://support.huaweicloud.com/intl/zh-cn/api-obs/obs_04_0080.html)接口上传文件。](tag:hk)
    > * [调用OBS的“PUT上传”接口上传文件。](tag:cmcc)
    > * 调用上述接口时，Content-MD5头必须填写，填写的值跟file_md5中的值相同，md5值获取详情请参考[使用Java代码生成文件内容的MD5值](metastudio_02_0052.xml)。
    > * 调用上述接口时，Content-Type头必须填写，填写的值根据不同的文件类型有所不同。
        文件类型为gif，Content-Type填写image/gif
        文件类型为jpeg、jpg，Content-Type填写image/jpeg
        文件类型为png，Content-Type填写image/png
        文件类型为mp4，Content-Type填写video/mp4
        文件类型为mp3，Content-Type填写audio/mp3
        文件类型为wav，Content-Type填写audio/wav
        其余所有类型，Content-Type填写application/octet-stream
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "b2f8a9e9c39b6dc7ed4c0cfd67366c6a",
  "upload_url": "https://{endpoint}:443/0d697589d98091f12f92c0073501cd79/8cb2f48a2cb006154794741933421100/b2f8a9e9c39b6dc7ed4c0cfd67366c6a.jpg?AccessKeyId=XCQKTA8IWQPCAUQS4SDA\u0026Expires=1671154644\u0026Signature=vXxiJTO239WZcG8sniotTe9qOc4%3D"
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
