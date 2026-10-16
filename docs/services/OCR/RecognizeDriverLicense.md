# RecognizeDriverLicense

识别用户上传的驾驶证图片（或者用户提供的华为云上OBS的驾驶证图片文件的URL）中主页与副页的文字内容，并将识别的结果返回给用户。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section6)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

说明： 

如果图片中包含多张卡证票据，请调用[智能分类识别](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=OCR&api=AutoClassification)服务。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/driver-license`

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
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_issuing_authority
    optional    boolean    body    是否返回发证机关的开关，可选值包括：
    true：返回发证机关
    false：不返回发证机关
    
    如果无该参数，系统默认不返回发证机关。如果输入参数不是Boolean类型，则会报非法参数错误。
  --return_text_location
    optional    boolean    body    识别到的文字块的区域位置信息。可选值包括：
    - true：返回各个文字块区域
    - false：不返回各个文字块区域
    
    如果无该参数，系统默认不返回文字块区域。如果输入参数不是Boolean类型，则会报非法参数错误。
  --side
    optional    string    body    检测场景:
    - front：驾驶证主页。
    - back：驾驶证副页。
    - double_side：驾驶证双页信息
    
    > 说明：如果参数值为空或无该参数，系统默认识别主页，建议填写，准确率更高。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于100px，最长边不超过8192px。支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeDriverLicense --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeDriverLicense --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_issuing_authority": true,
    "return_text_location": true,
    "side": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeDriverLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.type
    string    驾驶证类型。
    normal：纸质驾驶证
    electronic：电子驾驶证
  result.number
    string    驾驶证号。
  result.name
    string    姓名。
  result.sex
    string    性别。
  result.nationality
    string    国籍。
  result.address
    string    住址。
  result.birth
    string    出生日期。
  result.issue_date
    string    初次领证日期。
  result.class
    string    准驾类型。
  result.valid_from
    string    有效起始日期。
  result.valid_to
    string    有效结束日期。
  result.issuing_authority
    string    发证机关。
  result.file_number
    string    档案编号。
  result.record
    string    记录。
  result.accumulated_scores
    string    累积记分。
  result.status.[N]
    array<string>    状态。
  result.generation_date
    string    生成时间。
  result.current_time
    string    当前时间。
  result.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
  result.front.type
    string    驾驶证类型。
    normal：纸质驾驶证
    electronic：电子驾驶证
  result.front.number
    string    驾驶证号。
  result.front.name
    string    姓名。
  result.front.sex
    string    性别。
  result.front.nationality
    string    国籍。
  result.front.address
    string    住址。
  result.front.birth
    string    出生日期。
  result.front.issue_date
    string    初次领证日期。
  result.front.class
    string    准驾类型。
  result.front.valid_from
    string    有效起始日期。
  result.front.valid_to
    string    有效结束日期。
  result.front.issuing_authority
    string    发证机关。
  result.front.accumulated_scores
    string    累积记分。
  result.front.status.[N]
    array<string>    状态。
  result.front.generation_date
    string    生成时间。
  result.front.current_time
    string    当前时间。
  result.front.file_number
    string    档案编号。 
    > 说明：当驾驶证类型为电子驾驶证时才返回。
  result.front.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
  result.back.type
    string    驾驶证类型。
    normal：纸质驾驶证
    electronic：电子驾驶证
  result.back.number
    string    驾驶证号。
  result.back.name
    string    姓名。
  result.back.issuing_authority
    string    发证机关。
  result.back.address
    string    住址。
  result.back.file_number
    string    档案编号。
    > 说明：当驾驶证类型为纸质驾驶证时才返回。
  result.back.record
    string    记录。
  result.back.text_location
    object    对应所有在原图上识别到的字段位置信息，包含所有文字区域四个顶点的二维坐标（x,y）。采用图像坐标系，坐标原点为图片左上角，x轴沿水平方向，y轴沿竖直方向。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "back": {
      "file_number": "4403XXXXXXXX",
      "name": "张三",
      "number": "362XXXXXXXXXXXXXXXX",
      "record": "实习期至2005年08月26日。",
      "type": "normal"
    },
    "front": {
      "address": "XX省XX市XX区XX街道XX号",
      "birth": "2000-03-06",
      "class": "C1",
      "issue_date": "2000-03-06",
      "name": "张三",
      "nationality": "中国",
      "number": "362XXXXXXXXXXXXXXXX",
      "sex": "男",
      "type": "normal",
      "valid_from": "2004-08-26",
      "valid_to": "2034-08-26"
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
