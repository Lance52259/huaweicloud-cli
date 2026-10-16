# RecognizeMacaoIdCard

识别澳门身份证图片中的文字内容，并将识别的结果返回给用户。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/macao-id-card`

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
  --image
    optional    string    body    与url二选一。
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片Base64编码示例
    如/9j/4AAQSkZJRgABAg...，带有多余前缀会产生The image format is not supported报错。
  --return_portrait_image
    optional    boolean    body    是否返回头像内容开关，可选值如下所示：
    - true: 返回身份证头像照片的 base64 编码
    - false: 不返回身份证头像照片的 base64 编码
    未传入该参数时默认为“false”，即不返回身份证头像照片的 base64 编码。
  --side
    optional    string    body    front：身份证正面
    back：身份证背面
    
    如果参数值为空或无该参数，系统自动识别，建议填写，准确率更高。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15像素，最长边不超过8192像素。支持JPG/PNG/BMP/TIFF格式。
    图片的url路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)>。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeMacaoIdCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeMacaoIdCard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image": "value",
    "return_portrait_image": true,
    "side": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeMacaoIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.side
    string    证件图片正反面信息。可选值包括：
    - "front": 证件图片为正面
    - "back": 证件图片为反面
  result.name
    string    姓名。
  result.name_en
    string    英文姓名，姓名单词之间使用空格进行间隔。
  result.sex
    string    性别，返回“男”或“女”。
  result.issue_date
    string    本次发证日期。
  result.expiry_date
    string    证件有效期。
  result.birth_date
    string    出生日期。
  result.initial_issue_date
    string    首次发证日期。
  result.height
    string    身高。
  result.number
    string    身份证号。
  result.symbols
    string    身份证上的字母代码，表示出生地等信息。
  result.machine_code1
    string    身份证背面第一行机器码。
  result.machine_code2
    string    身份证背面第二行机器码。
  result.machine_code3
    string    身份证背面第三行机器码。
  result.portrait_image
    string    身份证头像照片的Base64编码。
    若入参“return_portrait_image”字段缺失时，则此字段不存在。
  result.confidence
    object    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。注：置信度由算法给出，不直接等价于对应字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "birth_date": "08-08-1980",
    "confidence": {
      "birth_date": 0.9234,
      "expiry_date": 0.9234,
      "height": 0.9234,
      "initial_issue_date": 0.9234,
      "issue_date": 0.9234,
      "name": 0.9234,
      "name_en": 0.9234,
      "number": 0.9234,
      "sex": 0.9234,
      "symbols": 0.9234
    },
    "expiry_date": "08-08-2022",
    "height": "166",
    "initial_issue_date": "18-02-2000",
    "issue_date": "08-08-2012",
    "name": "张三",
    "name_en": "ZHANG, SAN",
    "number": "784-1995-xxxxxxx-4",
    "sex": "M",
    "symbols": "AS"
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
