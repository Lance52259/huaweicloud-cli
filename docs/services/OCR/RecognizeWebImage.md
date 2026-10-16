# RecognizeWebImage

识别网络图片中的文字内容，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section2)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/web-image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。OCR支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    获取方法：[进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面,](tag:hc)[进入“[企业项目管理](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list)”页面,](tag:hk)单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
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
  --detect_font
    optional    boolean    body    为Boolean类型，若不传该字段，默认不检测切片字体，为True时，将检测切片的字体类型，并返回最相似的5种字体名称。
  --detect_text_direction
    optional    boolean    body    为Boolean类型，若不传该字段，默认为True，即检测每个字段的文字方向。为False时，则不检测文字方向。若图片中所有文字方向均是水平朝上时，建议将该值设为False，即不检测文字方向。
  --extract_type.[N]
    optional    array<string>    body    结构化数据提取参数列表，目前只支持联系人信息、图像宽高，其入参值分别为"contact_info"，"image_size"，若该字段为空列表或缺失该字段，默认不提取。
  --image
    optional    string    body    与url二选一。
    
    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过30000px，支持JPEG、JPG、PNG、BMP、TIFF、GIF、WEBP格式。
    
    图片文件Base64编码字符串，[点击[这里](https://support.huaweicloud.com/ocr_faq/ocr_01_0032.html)](tag:hc)[点击[这里](https://support.huaweicloud.com/intl/zh-cn/ocr_faq/ocr_01_0032.html)](tag:hk)查看详细获取方式。
  --url
    optional    string    body    与image二选一。
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片最小边不小于15px，最长边不超过30000px，支持JPEG、JPG、PNG、BMP、TIFF、GIF、WEBP格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，[详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。](tag:hc)[详情参见[配置OBS访问权限](https://support.huaweicloud.com/intl/zh-cn/api-ocr/ocr_03_0132.html)。](tag:hk) 
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizeWebImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizeWebImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_direction": true,
    "detect_font": true,
    "detect_text_direction": true,
    "extract_type": [
      {}
    ],
    "image": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizeWebImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.words_block_count
    integer    代表检测识别出来的文字块数目。
  result.words_block_list.[N].words
    string    文字块识别结果。
  result.words_block_list.[N].confidence
    number    相关字段的置信度信息，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。
    置信度由算法给出，不直接等价于对应字段的准确率。
  result.words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息。
  result.words_block_list.[N].font_list.[N]
    array<string>    文字块所属字体类型，列表形式，表示与文字块的文字最接近的字体类型。
  result.words_block_list.[N].font_scores.[N]
    array<number>    文字块所属字体类型的概率，列表形式，与font_list一一对应，表示文字块的文字属于某种字体类型的概率。
  result.extracted_data.contact_info.name
    string    传入contact_info时的返回，为姓名。
  result.extracted_data.contact_info.phone
    string    传入contact_info时的返回，联系电话。
  result.extracted_data.contact_info.province
    string    传入contact_info时的返回，省。
  result.extracted_data.contact_info.city
    string    传入contact_info时的返回，市。
  result.extracted_data.contact_info.district
    string    传入contact_info时的返回，县区。
  result.extracted_data.contact_info.detail_address
    string    传入contact_info时的返回，详细地址（不含省市区）。
  result.extracted_data.image_size.height
    integer    传入image_size时的返回，为图像高度。
  result.extracted_data.image_size.width
    integer    传入image_size时的返回，为图像宽度。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "extracted_data": {
      "contact_info": {
        "city": "深圳市",
        "detail_address": "五和大道华为D区",
        "district": "龙岗区",
        "name": "张三",
        "phone": "13112345678",
        "province": "广东省"
      },
      "image_size": {
        "height": 480,
        "width": 640
      }
    },
    "words_block_count": 2,
    "words_block_list": [
      {
        "confidence": 0.9188,
        "font_list": [
          "黑体",
          "Arial",
          "华文中宋体",
          "微软正黑粗体",
          "文泉驿等宽正黑体"
        ],
        "font_scores": [
          0.36,
          0.2761,
          0.2117,
          0.0616,
          0.0606
        ],
        "location": [
          [
            13,
            476
          ],
          [
            91,
            332
          ],
          [
            125,
            351
          ],
          [
            48,
            494
          ]
        ],
        "words": "收件人：张三，联系电话：13112345678，收件地址：广东省深圳市龙岗区五和大道华为D区"
      },
      {
        "confidence": 0.8631,
        "font_list": [
          "方正铭石体",
          "方正黑简体",
          "文泉驿等宽正黑体",
          "腾祥孔淼石头简体",
          "微软正黑粗体"
        ],
        "font_scores": [
          0.9999,
          0,
          0,
          0,
          0
        ],
        "location": [
          [
            13,
            476
          ],
          [
            91,
            332
          ],
          [
            125,
            351
          ],
          [
            48,
            494
          ]
        ],
        "words": "方正字体"
      }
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
