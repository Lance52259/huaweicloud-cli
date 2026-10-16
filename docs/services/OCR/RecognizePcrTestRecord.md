# RecognizePcrTestRecord

识别核酸检测记录中的文字信息，并将识别的结构化结果返回给用户。PCR，全称Polymerase chain reaction,即聚合酶链式反应。PCR-test也为大众所认知为新型冠状病毒核酸检测测试。

- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/pcr-test-record`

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
    optional    boolean    body    校正图片的倾斜角度开关，可选值如下所示：
    - true：校正图片的倾斜角度
    - false：不校正图片的倾斜角度
    
    支持任意角度的校正，未传入该参数时默认为“false”。
  --image
    optional    string    body    图片的Base64编码，要求单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。图片尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF格式。
  --url
    optional    string    body    与image二选一
    
    单个图片其对应的Base64编码不超过10MB。文件在Base64编码后会大于文件原本大小，请注意做好边界判断，建议文件大小不超过7MB。
    图片尺寸不小于15×15像素，最长边不超过8192像素，支持JPG/PNG/BMP/TIFF格式。
    图片的URL路径，目前支持：
    - 公网http/https url
    - OBS提供的url，使用OBS数据需要进行授权。包括对服务授权、临时授权、匿名公开授权，详情参见[配置OBS访问权限](https://support.huaweicloud.com/api-ocr/ocr_03_0132.html)。
    > 说明：
    - 接口响应时间依赖于图片的下载时间，如果图片下载时间过长，会返回接口调用失败。
    - 请保证被检测图片所在的存储服务稳定可靠，推荐使用OBS服务存储图片数据。
    - url中不能存在中文字符，若存在，中文需要进行utf8编码。
```

## 请求示例

1. 执行 `hcloud OCR RecognizePcrTestRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OCR RecognizePcrTestRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "detect_direction": true,
    "image": "value",
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OCR RecognizePcrTestRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.name
    string    姓名
  result.sampling_time
    string    核酸检测采样时间
  result.test_time
    string    核酸检测结果更新时间
  result.test_result
    string    核酸检测结果，可选值包括：
     - "positive",即阳性
     - "negative",即阴性
     - "unknown",未知
  result.confidence.name
    number    姓名的置信度
  result.confidence.sampling_time
    number    核酸检测采样时间的置信度
  result.confidence.test_time
    number    核酸检测结果更新时间的置信度
  result.confidence.test_result
    number    核酸检测结果的置信度
  result.words_block_count
    integer    代表检测识别出来的文字块数目。
  result.words_block_list.[N].words
    string    文字块识别结果。
  result.words_block_list.[N].location.[N].[N]
    array<integer>    文字块的区域位置信息
  result.words_block_list.[N].confidence
    number    字段的平均置信度，置信度越大，表示本次识别的对应字段的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于对应字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "confidence": {
      "name": "0.9852",
      "sampling_time": "0.5352",
      "test_result": "0.8745",
      "test_time": "0.6874"
    },
    "name": "尹",
    "sampling_time": "2022-04-24 11:51",
    "test_result": "negative",
    "test_time": "2022-04-24 17:51",
    "words_block_count": 26,
    "words_block_list": [
      {
        "confidence": 0.8327,
        "location": [
          [
            754,
            21
          ],
          [
            855,
            21
          ],
          [
            855,
            60
          ],
          [
            754,
            60
          ]
        ],
        "words": "核酸检测记录"
      },
      {
        "confidence": 0.7972,
        "location": [
          [
            929,
            22
          ],
          [
            1022,
            22
          ],
          [
            1022,
            59
          ],
          [
            929,
            59
          ]
        ],
        "words": "外省核酸查不到？点这里\u003e\u003e"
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
