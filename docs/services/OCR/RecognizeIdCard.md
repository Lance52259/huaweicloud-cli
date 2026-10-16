# RecognizeIdCard

识别身份证图片中的文字内容，并将识别的结果返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section5)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

说明： 

身份证识别支持中华人民共和国居民身份证识别。

如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/id-card`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用OCR服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用OCR服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用OCR服务，账单的企业项目会被分类到"default"中。
  --detect_blocking_within_border
    optional    boolean    body    身份证图像边框内部是否有异物遮挡的告警功能开关，默认false，可选值如下：
    
    - true ：开启身份证边框内部异物遮挡告警功能
    - false : 关闭身份证边框内部异物遮挡告警功能
  --detect_blur
    optional    boolean    body    身份证图像模糊告警功能的开关，默认false，可选值如下：
    
    - true ：开启身份证图像模糊告警功能
    - false : 关闭身份证图像模糊告警功能
  --detect_border_integrity
    optional    boolean    body    身份证图像边框完整性告警功能开关，默认false，可选值如下：
    
    - true ：打开身份证图像边框完整性告警功能
    - false : 关闭身份证图像边框完整性告警功能
  --detect_copy
    optional    boolean    body    返回判断身份证图像是否是黑白复印件的开关，默认false，可选值如下所示：
    
    - true ：开启判断身份证图像是否是复印件功能
    
    - false : 关闭身份证图像是否是复印件功能
  --detect_glare
    optional    boolean    body    身份证反光告警功能开关，默认false，可选值如下：
    
    - true ：开启身份证反光告警功能 
    - false : 关闭身份证反光告警功能
  --detect_interim
    optional    boolean    body    临时身份证告警功能开关，默认false，可选值如下：
    
    - true ：开启临时身份证告警功能
    - false : 关闭临时身份证告警功能
  --detect_reproduce
    optional    boolean    body    返回判断身份证图像是否经过翻拍的开关，默认false，可选值如下所示：
    
    - true ：开启判断身份证图像是否经过翻拍功能
    
    - false：关闭判断身份证图像是否经过翻拍功能
  --detect_tampering
    optional    boolean    body    身份证图像PS告警功能开关，默认false，可选值如下：
    
    - true ：开启身份证图像PS告警功能
    - false : 关闭身份证图像告警功能
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_adjusted_image
    optional    boolean    body    返回身份证卡面（base64码）的开关，默认false，可选值如下所示：
    
    - true ：开启身份证卡面（base64码）的功能
    - false : 关闭身份证卡面（base64码）的功能
  --return_portrait_image
    optional    boolean    body    返回头像图片信息（base64码）的开关，默认false，可选值如下所示：
    
    - true ：开启头像图片信息（base64码）的功能
    - false : 关闭头像图片信息（base64码）的功能
  --return_portrait_location
    optional    boolean    body    返回头像位置信息的开关，默认false，可选值如下所示：
    
    - true ：开启返回头像位置信息的功能
    - false : 关闭返回头像位置信息的功能
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    
    - true：返回各个文字块区域
    
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_verification
    optional    boolean    body    返回校验身份证号等信息的开关，默认false，可选值如下所示：
    
    - true：返回校验信息
    
    - false：不返回校验信息
  --side
    optional    string    body    - front：身份证人像面。
    - back：身份证国徽面。
    - double_side：身份证双面信息
    > 说明： 如果参数值为空或无该参数，系统自动识别，建议填写，准确率更高。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeIdCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeIdCard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_blocking_within_border": true,
    "detect_blur": true,
    "detect_border_integrity": true,
    "detect_copy": true,
    "detect_glare": true,
    "detect_interim": true,
    "detect_reproduce": true,
    "detect_tampering": true,
    "image": "value",
    "return_adjusted_image": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
    "return_text_location": true,
    "return_verification": true,
    "side": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.name
    string    姓名。
  result.sex
    string    性别。
  result.birth
    string    出生日期。
  result.ethnicity
    string    民族。
  result.address
    string    地址。
  result.number
    string    身份证号。
  result.issue
    string    发证机关。
  result.valid_from
    string    有效起始日期。
  result.valid_to
    string    有效结束日期。
    
    > 说明：
    - 身份证识别支持中华人民共和国居民身份证识别。
  result.verification_result.valid_number
    boolean    身份证号规则校验是否通过。
    - true：表示身份证号规则校验通过。
    - false：表示身份证号规则校验不通过。
    当识别结果为单页，身份证图片是国徽面时，默认是false。输入参数side为double_side时，该字典仅在front字段中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.verification_result.valid_birth
    boolean    出生日期与身份证号所表示的出生日期是否一致。
    - true：出生日期与身份证号所表示的出生日期一致。
    - false：出生日期与身份证号所表示的出生日期不一致。
    当识别结果为单页，身份证图片是国徽面，或者身份证号规则校验不通过时，默认是false。输入参数side为double_side时，该字段仅在front字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.verification_result.valid_sex
    boolean    性别与身份证号所表示的性别信息是否一致。
    -true：性别与身份证号所表示的性别信息一致
    -false：性别与身份证号所表示的性别信息不一致。
    当识别结果为单页，身份证图片是国徽面，或者身份证号规则校验不通过时，默认是false。输入参数side为double_side时，该字段仅在front字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.verification_result.valid_date
    boolean    当前日期是否在有效期内。
    - true：表示当前日期在有效期内。
    - false：表示当前日期不在有效期内。
    当识别结果为单页，身份证图片是人像面时，默认是false。输入参数side为double_side时，该字段仅在back字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.verification_result.valid_validity_period
    boolean    身份证有效日期是否合法。
    - true：表示身份证的有效日期合法
    - false：表示身份证有效日期非法
    当识别结果为单页，身份证图片是人像面时，默认是false。输入参数side为double_side时，该字段仅在back字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    仅return_text_location设置为true时才返回。
  result.portrait_image
    string    身份证头像图片信息的base64码结果。
    
    > 说明：
    - 仅在输入参数return_portrait_image为true时，返回该字段。
    - 当输入为身份证背面时返回为空字符串。
  result.adjusted_image
    string    身份证卡面图片信息的base64码结果。
    
    > 说明：
    - 仅在输入参数return_adjusted_image为true时，返回该字段。
  result.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.detect_reproduce_result
    boolean    身份证图像是否翻拍告警结果。
    - true：表示身份证图片经过翻拍。
    - false：表示身份证图片未经过翻拍。
    仅在输入参数detect_reproduce为true时，返回该字段。
  result.detect_copy_result
    boolean    身份证图像是否黑白复印件告警结果。
    - true：表示身份证图片是复印件。
    - false”表示身份证图片是原件。
    仅在输入参数detect_copy为true时，返回该字段。
  result.detect_tampering_result
    boolean    身份证图片是否PS告警结果。
    - true：表示身份证经过PS。
    - false：表示未经过PS。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.detect_border_integrity_result
    boolean    身份证图片边框完整性告警结果。
    - true：表示边框不完整
    - false：表示边框完整。
    仅在输入参数detect_border_integrity为true时，返回该字段。
  result.detect_blocking_within_border_result
    boolean    身份证图像框内是否存在遮挡的告警结果。
    - true：表示边框内部存在遮挡。
    - false：表示边框内部不存在遮挡。
    仅在输入参数detect_blocking_within_border为true时，返回该字段。
  result.detect_blur_result
    boolean    身份证模糊告警结果。
    - true：表示身份证图片较模糊。
    - false：表示身份证清晰。
    仅在输入参数detect_blur为true时，返回该字段。
  result.detect_interim_result
    boolean    临时身份证告警结果。
    - true：表示是临时身份证。
    - false：表示非临时身份证。
    仅在输入参数detect_interim为true时，返回该字段。
  result.detect_glare_result
    boolean    身份证反光告警结果。
    - true：表示身份证图片存在反光。
    - false：表示是身份证不存在反光。
    仅在输入参数detect_glare为true时，返回该字段。
  result.score_info.tampering_score
    integer    身份证PS告警分数，分数越高，PS的可能性越高。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.score_info.interim_score
    integer    临时身份证告警分数，分数越高，临时身份证的可能性越高。
    仅在传入参数detect_interim为true时，返回该字段。
  result.score_info.reproduce_score
    integer    身份证翻拍告警分数，分数越高，身份证图像经过翻拍的可能性越高。
    仅在传入参数detect_reproduce为true时，返回该字段。
  result.score_info.copy_score
    integer    身份证复印告警分数, 分数越高，身份证图像是复印件的可能性越高。
    仅在传入参数detect_copy为true时，返回该字段。
  result.score_info.border_integrity_score
    integer    身份证边缘完整性告警的分数，分数越高，身份证图像边缘不完整的可能性越高。
    仅在传入参数detect_border_integrity为true时，返回该字段。
  result.score_info.blur_score
    integer    身份证模糊告警分数，分数越高，身份证图像模糊的可能性越高。
    仅在传入参数detect_blur为true时，返回该字段。
  result.score_info.glare_score
    integer    身份证反光告警分数，分数越高，身份证图像存在反光的可能性越高。
    仅在传入参数detect_glare为true时，返回该字段。
  result.score_info.blocking_within_border_score
    integer    身份证图像框内是否有遮挡的告警分数，分数越高，身份证图像框内存在异物遮挡的可能性越高。
    仅在传入参数detect_blocking_within_border为true时，返回该字段。
  result.front.name
    string    姓名。
  result.front.sex
    string    性别。
  result.front.birth
    string    出生日期。
  result.front.ethnicity
    string    民族。
  result.front.address
    string    地址。
  result.front.number
    string    身份证号。
  result.front.portrait_image
    string    身份证头像图片信息的base64码结果。
    
    > 说明：
    - 仅在输入参数return_portrait_image为true时，返回该字段。
    - 当输入为身份证背面时返回为空字符串。
  result.front.adjusted_image
    string    身份证卡面图片信息的base64码结果。
    
    > 说明：
    - 仅在输入参数return_adjusted_image为true时，返回该字段。
  result.front.verification_result.valid_number
    boolean    身份证号规则校验是否通过。
    - true：表示身份证号规则校验通过。
    - false：表示身份证号规则校验不通过。
    当识别结果为单页，身份证图片是国徽面时，默认是false。输入参数side为double_side时，该字典仅在front字段中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.front.verification_result.valid_birth
    boolean    出生日期与身份证号所表示的出生日期是否一致。
    - true：出生日期与身份证号所表示的出生日期一致。
    - false：出生日期与身份证号所表示的出生日期不一致。
    当识别结果为单页，身份证图片是国徽面，或者身份证号规则校验不通过时，默认是false。输入参数side为double_side时，该字段仅在front字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.front.verification_result.valid_sex
    boolean    性别与身份证号所表示的性别信息是否一致。
    -true：性别与身份证号所表示的性别信息一致
    -false：性别与身份证号所表示的性别信息不一致。
    当识别结果为单页，身份证图片是国徽面，或者身份证号规则校验不通过时，默认是false。输入参数side为double_side时，该字段仅在front字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.front.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    仅return_text_location设置为true时才返回。
  result.front.portrait_location.[N].[N]
    array<integer>    头像在原图上的位置
  result.front.detect_reproduce_result
    boolean    身份证图像是否翻拍告警结果。
    - true：表示身份证图片经过翻拍。
    - false：表示身份证图片未经过翻拍。
    仅在输入参数detect_reproduce为true时，返回该字段。
  result.front.detect_copy_result
    boolean    身份证图像是否黑白复印件告警结果。
    - true：表示身份证图片是复印件。
    - false”表示身份证图片是原件。
    仅在输入参数detect_copy为true时，返回该字段。
  result.front.detect_tampering_result
    boolean    身份证图片是否PS告警结果。
    - true：表示身份证经过PS。
    - false：表示未经过PS。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.front.detect_border_integrity_result
    boolean    身份证图片边框完整性告警结果。
    - true：表示边框不完整
    - false：表示边框完整。
    仅在输入参数detect_border_integrity为true时，返回该字段。
  result.front.detect_blocking_within_border_result
    boolean    身份证图像框内是否存在遮挡的告警结果。
    - true：表示边框内部存在遮挡。
    - false：表示边框内部不存在遮挡。
    仅在输入参数detect_blocking_within_border为true时，返回该字段。
  result.front.detect_blur_result
    boolean    身份证模糊告警结果。
    - true：表示身份证图片较模糊。
    - false：表示身份证清晰。
    仅在输入参数detect_blur为true时，返回该字段。
  result.front.detect_interim_result
    boolean    临时身份证告警结果。
    - true：表示是临时身份证。
    - false：表示非临时身份证。
    仅在输入参数detect_interim为true时，返回该字段。
  result.front.detect_glare_result
    boolean    身份证反光告警结果。
    - true：表示身份证图片存在反光。
    - false：表示是身份证不存在反光。
    仅在输入参数detect_glare为true时，返回该字段。
  result.front.score_info.tampering_score
    integer    身份证PS告警分数，分数越高，PS的可能性越高。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.front.score_info.interim_score
    integer    临时身份证告警分数，分数越高，临时身份证的可能性越高。
    仅在传入参数detect_interim为true时，返回该字段。
  result.front.score_info.reproduce_score
    integer    身份证翻拍告警分数，分数越高，身份证图像经过翻拍的可能性越高。
    仅在传入参数detect_reproduce为true时，返回该字段。
  result.front.score_info.copy_score
    integer    身份证复印告警分数, 分数越高，身份证图像是复印件的可能性越高。
    仅在传入参数detect_copy为true时，返回该字段。
  result.front.score_info.border_integrity_score
    integer    身份证边缘完整性告警的分数，分数越高，身份证图像边缘不完整的可能性越高。
    仅在传入参数detect_border_integrity为true时，返回该字段。
  result.front.score_info.blur_score
    integer    身份证模糊告警分数，分数越高，身份证图像模糊的可能性越高。
    仅在传入参数detect_blur为true时，返回该字段。
  result.front.score_info.glare_score
    integer    身份证反光告警分数，分数越高，身份证图像存在反光的可能性越高。
    仅在传入参数detect_glare为true时，返回该字段。
  result.front.score_info.blocking_within_border_score
    integer    身份证图像框内是否有遮挡的告警分数，分数越高，身份证图像框内存在异物遮挡的可能性越高。
    仅在传入参数detect_blocking_within_border为true时，返回该字段。
  result.back.issue
    string    发证机关。
  result.back.valid_from
    string    有效起始日期。
  result.back.valid_to
    string    有效结束日期。
  result.back.adjusted_image
    string    身份证卡面图片信息的base64码结果。
    
    > 说明：
    - 仅在输入参数return_adjusted_image为true时，返回该字段。
  result.back.verification_result.valid_date
    boolean    当前日期是否在有效期内。
    - true：表示当前日期在有效期内。
    - false：表示当前日期不在有效期内。
    当识别结果为单页，身份证图片是人像面时，默认是false。输入参数side为double_side时，该字段仅在back字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.back.verification_result.valid_validity_period
    boolean    身份证有效日期是否合法。
    - true：表示身份证的有效日期合法
    - false：表示身份证有效日期非法
    当识别结果为单页，身份证图片是人像面时，默认是false。输入参数side为double_side时，该字段仅在back字典中存在。
    仅在输入参数return_verification为true时，返回该字段。
  result.back.text_location
    object    文本框在原图位置。输出左上、右上、右下、左下四个点坐标。
    仅return_text_location设置为true时才返回。
  result.back.detect_reproduce_result
    boolean    身份证图像是否翻拍告警结果。
    - true：表示身份证图片经过翻拍。
    - false：表示身份证图片未经过翻拍。
    仅在输入参数detect_reproduce为true时，返回该字段。
  result.back.detect_copy_result
    boolean    身份证图像是否黑白复印件告警结果。
    - true：表示身份证图片是复印件。
    - false”表示身份证图片是原件。
    仅在输入参数detect_copy为true时，返回该字段。
  result.back.detect_tampering_result
    boolean    身份证图片是否PS告警结果。
    - true：表示身份证经过PS。
    - false：表示未经过PS。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.back.detect_border_integrity_result
    boolean    身份证图片边框完整性告警结果。
    - true：表示边框不完整
    - false：表示边框完整。
    仅在输入参数detect_border_integrity为true时，返回该字段。
  result.back.detect_blocking_within_border_result
    boolean    身份证图像框内是否存在遮挡的告警结果。
    - true：表示边框内部存在遮挡。
    - false：表示边框内部不存在遮挡。
    仅在输入参数detect_blocking_within_border为true时，返回该字段。
  result.back.detect_blur_result
    boolean    身份证模糊告警结果。
    - true：表示身份证图片较模糊。
    - false：表示身份证清晰。
    仅在输入参数detect_blur为true时，返回该字段。
  result.back.detect_interim_result
    boolean    临时身份证告警结果。
    - true：表示是临时身份证。
    - false：表示非临时身份证。
    仅在输入参数detect_interim为true时，返回该字段。
  result.back.detect_glare_result
    boolean    身份证反光告警结果。
    - true：表示身份证图片存在反光。
    - false：表示是身份证不存在反光。
    仅在输入参数detect_glare为true时，返回该字段。
  result.back.score_info.tampering_score
    integer    身份证PS告警分数，分数越高，PS的可能性越高。
    仅在传入参数detect_tampering为true时，返回该字段。
  result.back.score_info.interim_score
    integer    临时身份证告警分数，分数越高，临时身份证的可能性越高。
    仅在传入参数detect_interim为true时，返回该字段。
  result.back.score_info.reproduce_score
    integer    身份证翻拍告警分数，分数越高，身份证图像经过翻拍的可能性越高。
    仅在传入参数detect_reproduce为true时，返回该字段。
  result.back.score_info.copy_score
    integer    身份证复印告警分数, 分数越高，身份证图像是复印件的可能性越高。
    仅在传入参数detect_copy为true时，返回该字段。
  result.back.score_info.border_integrity_score
    integer    身份证边缘完整性告警的分数，分数越高，身份证图像边缘不完整的可能性越高。
    仅在传入参数detect_border_integrity为true时，返回该字段。
  result.back.score_info.blur_score
    integer    身份证模糊告警分数，分数越高，身份证图像模糊的可能性越高。
    仅在传入参数detect_blur为true时，返回该字段。
  result.back.score_info.glare_score
    integer    身份证反光告警分数，分数越高，身份证图像存在反光的可能性越高。
    仅在传入参数detect_glare为true时，返回该字段。
  result.back.score_info.blocking_within_border_score
    integer    身份证图像框内是否有遮挡的告警分数，分数越高，身份证图像框内存在异物遮挡的可能性越高。
    仅在传入参数detect_blocking_within_border为true时，返回该字段。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": "XX省XX市XX区XX街道XX号",
    "adjusted_image": "/9j/4AAQSkZJRgABAQAAAQAB....",
    "birth": "2000-03-06",
    "detect_copy_result": true,
    "detect_reproduce_result": true,
    "ethnicity": "汉",
    "name": "张三",
    "number": "610XXXXXXXXXXXXXXX",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAAD....",
    "sex": "男",
    "verification_result": {
      "valid_birth": true,
      "valid_date": false,
      "valid_number": true,
      "valid_sex": true
    }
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
