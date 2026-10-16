# RecognizeAutoIdDocClassification

支持9类证件的分类和告警检测，以JSON格式返回结果。支持的证件类型有秘鲁身份证、柬文身份证、香港身份证、澳门身份证、缅文身份证、缅文驾驶证、泰文身份证、护照和中华人民共和国居民身份证。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/auto-id-doc-classification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --alarm
    optional    boolean    body    证件告警检测功能的开关，默认false，取值范围如下：
    
    - true：开启证件图像告警功能。
    - false：关闭证件图像告警功能。
  --data
    optional    string    body    该参数与url二选一。
    
    图片的Base64编码，单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议图片大小不超过7MB。
    图片尺寸不小于15px，最长边不超过8192px，支持JPEG/JPG/PNG/BMP/TIFF格式。
    图片Base64编码示例如/9j/4AAQSkZJRgABAg...，带有多余前缀会产生The image format is not supported报错。
  --url
    optional    string    body    与data二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15px，最长边不超过8192px，支持JPEG/JPG/PNG/BMP/TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeAutoIdDocClassification --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeAutoIdDocClassification --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm": true,
    "data": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeAutoIdDocClassification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.type
    string    证件的类型，支持的证件类型如表1所示： 
     **表1* 支持的证件类型
    | 证件类型               | 类型描述                 |
    | ---------------------- | ------------------------ |
    | peru_id_card           | 秘鲁身份证               |
    | cambodian_id_card      | 柬文身份证               |
    | hongkong_id_card       | 香港身份证               |
    | macao_id_card          | 澳门身份证               |
    | myanmar_driver_license | 缅文驾驶证               |
    | myanmar_id_card        | 缅文身份证               |
    | passport               | 护照                     |
    | thailand_id_card       | 泰文身份证               |
    | id_card                | 中华人民共和国居民身份证 |
  result.location.[N].[N]
    array<integer>    证件的区域位置信息。
  result.confidence
    number    证件位置的置信度。
  result.alarm_result.detect_blur_result
    boolean    证件图像模糊告警结果。
    - true：表示证件图片较模糊。
    - false：表示证件清晰。
  result.alarm_result.detect_glare_result
    boolean    证件图像反光告警结果。
    - true：表示证件图片存在反光。
    - false：表示证件图片不存在反光。
  result.alarm_result.detect_blocking_within_border_result
    boolean    证件图像框内遮挡告警结果。
    - true：表示证件图片存在框内遮挡。
    - false：表示证件图片不存在框内遮挡。
  result.alarm_result.detect_insufficient_lighting_result
    boolean    证件图像过暗告警结果。
    - true：表示证件图片过暗。
    - false：表示证件图片光线正常。
  result.alarm_result.detect_copy_result
    boolean    证件图像是否黑白复印件告警结果。
    - true：表示证件是复印件。
    - false：表示证件是原件。
  result.alarm_result.detect_border_integrity_result
    boolean    证件图像边框完整性告警结果。
    - true：表示边框不完整。
    - false：表示边框完整。
  result.alarm_result.detect_reproduce_result
    boolean    证件图像是否翻拍告警结果。
    - true：表示证件图片经过翻拍。
    - false：表示证件图片未经过翻拍。
  result.alarm_confidence.blur_score
    integer    证件图像模糊告警分数，分数越高，证件图像模糊的可能性越高。
  result.alarm_confidence.glare_score
    integer    证件图像反光告警分数，分数越高，证件图像反光的可能性越高。
  result.alarm_confidence.blocking_within_border_score
    integer    证件图像框内遮挡告警分数，分数越高，证件图像框内遮挡的可能性越高。
  result.alarm_confidence.insufficient_lighting_score
    integer    证件图像过暗告警分数，分数越高，证件图像过暗的可能性越高。
  result.alarm_confidence.copy_score
    integer    证件图像复印件告警分数，分数越高，证件图像是复印件的可能性越高。
  result.alarm_confidence.border_integrity_score
    integer    证件图像边框完整性告警分数，分数越高，证件图像边框不完整的可能性越高。
  result.alarm_confidence.reproduce_score
    integer    证件图像翻拍告警分数，分数越高，证件图像经过翻拍的可能性越高。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "alarm_confidence": {
      "blocking_within_border_score": 0,
      "blur_score": 98,
      "border_integrity_score": 0,
      "copy_score": 0,
      "glare_score": 0,
      "insufficient_lighting_score": 0,
      "reproduce_score": 0
    },
    "alarm_result": {
      "detect_blocking_within_border_result": false,
      "detect_blur_result": true,
      "detect_border_integrity_result": false,
      "detect_copy_result": false,
      "detect_glare_result": false,
      "detect_insufficient_lighting_result": false,
      "detect_reproduce_result": false
    },
    "confidence": 0.979,
    "location": [
      [
        275,
        125
      ],
      [
        860,
        165
      ],
      [
        916,
        634
      ],
      [
        255,
        633
      ]
    ],
    "type": "id_card"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
