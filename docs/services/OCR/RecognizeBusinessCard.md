# RecognizeBusinessCard

识别名片图片上的文字信息，并返回识别的结构化结果。支持对多种不同版式名片进行结构化信息提取。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section13)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/business-card`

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
  --detect_direction
    optional    boolean    body    图片朝向检测开关，可选值包括：
    - true：检测图片朝向;
    - false：不检测图片朝向。
    
    > 说明：
    - 支持任意角度的图片朝向检测。未传入该参数时默认为false，即不检测图片朝向。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    
    图片文件Base64编码字符串，点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)查看详细获取方式。
  --return_adjusted_image
    optional    boolean    body    返回矫正后的名片图像的BASE64编码的开关，可选值包括：
    - true：返回BASE64编码；
    - false：不返回BASE64编码。
    
    > 说明：
    - 未传入该参数时默认为false，即不返回BASE64编码。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeBusinessCard --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeBusinessCard --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_direction": true,
    "image": "value",
    "return_adjusted_image": true,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeBusinessCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.name.[N]
    array<string>    姓名列表。
  result.title.[N]
    array<string>    职位头衔列表。
  result.company.[N]
    array<string>    公司列表。
  result.department.[N]
    array<string>    部门列表。
  result.phone.[N]
    array<string>    联系方式列表。
  result.address.[N]
    array<string>    地址列表。
  result.email.[N]
    array<string>    邮箱列表。
  result.fax.[N]
    array<string>    传真列表。
  result.postcode.[N]
    array<string>    邮编列表。
  result.website.[N]
    array<string>    公司网址列表。
  result.extra_info_list.[N].item
    string    表示key值，可能是qq, wechat, alipay及bank等。
  result.extra_info_list.[N].value
    string    表示value值，对应qq, wechat, alipay及bank等的账号。
  result.extra_info_list.[N].note.[N]
    array<string>    对应item关联的额外信息，为bank时第一个默认为户名，第二个为开户行，为alipay时第一个默认为账号名。
  result.adjusted_image
    string    返回矫正后的名片图像的BASE64编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "address": [
      "深圳市坂田华为基地"
    ],
    "company": [
      "华为技术有限公司"
    ],
    "department": [
      "华为云EI服务产品部"
    ],
    "email": [
      "zhangsan@huawei.com"
    ],
    "extra_info_list": [
      {
        "item": "qq",
        "note": [],
        "value": "24242523"
      },
      {
        "item": "qq",
        "note": [],
        "value": "54363654"
      },
      {
        "item": "wechat",
        "note": [],
        "value": "13425642564"
      },
      {
        "item": "alipay",
        "note": [
          "张三"
        ],
        "value": "54454@qq.com"
      },
      {
        "item": "bank",
        "note": [
          "张三",
          "农行"
        ],
        "value": "6217866200004973114"
      },
      {
        "item": "bank",
        "note": [
          "张三",
          "工行"
        ],
        "value": "6217866200004973114"
      }
    ],
    "fax": [
      "0755 66542642"
    ],
    "name": [
      "张三"
    ],
    "phone": [
      "+86 189 2221 5230",
      "0755 545353232"
    ],
    "postcode": [],
    "title": [
      "销售总监"
    ],
    "website": [
      "www.huaweicloud.com"
    ]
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
