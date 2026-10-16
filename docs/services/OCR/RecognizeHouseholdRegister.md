# RecognizeHouseholdRegister

识别户口本中的文字信息，并返回识别的结构化结果。该接口的使用限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html#section11)，详细使用指导请参见[OCR服务使用简介](https://support.huaweicloud.com/qs-ocr/ocr_05_0001.html)章节。


- 云服务：OCR（OCR）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/ocr/household-register`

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
    图片最小边不小于15px，最长边不超过8192px，支持JPEG、JPG、PNG、BMP、TIFF格式。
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

```bash
hcloud OCR RecognizeHouseholdRegister --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].type
    string    类型。参数为“首页”或“登记页”。
  result.[N].location.[N].[N]
    array<integer>    户口本证件位置信息。
  result.[N].content.name
    string    姓名。
  result.[N].content.householder_relationship
    string    户主或与户主关系。
  result.[N].content.former_name
    string    曾用名。
  result.[N].content.sex
    string    性别。
  result.[N].content.birthplace
    string    出生地。
  result.[N].content.ethnicity
    string    民族。
  result.[N].content.origin_place
    string    籍贯。
  result.[N].content.birth_date
    string    出生日期。
  result.[N].content.other_address
    string    本市(县)其他住址。
  result.[N].content.religious_belief
    string    宗教信仰。
  result.[N].content.id_card_number
    string    公民身份证件编号。
  result.[N].content.height
    string    身高。
  result.[N].content.blood_type
    string    血型。
  result.[N].content.education
    string    文化程度。
  result.[N].content.marital_status
    string    婚姻状况。
  result.[N].content.military_service_status
    string    兵役情况。
  result.[N].content.work_place
    string    服务处所。
  result.[N].content.occupation
    string    职业。
  result.[N].content.migrated_to_city
    string    何时由何地迁来本市(县)。
  result.[N].content.migrated_to_address
    string    何时由何地迁来本址。
  result.[N].content.registrar_signature_seal
    string    承办人签章。
  result.[N].content.registration_date
    string    登记日期。
  result.[N].content.household_type
    string    户别。
  result.[N].content.household_number
    string    户号。
  result.[N].content.householder_name
    string    户主姓名。当type参数为“首页”时，返回此参数。
  result.[N].content.community
    string    社区。当type参数为“首页”时，返回此参数。
  result.[N].content.address
    string    住址。当type参数为“首页”时，返回此参数。
  result.[N].content.issue_date
    string    签发日期。当type参数为“首页”时，返回此参数。
  result.[N].content.police_station
    string    户口登记机关。当type参数为“首页”时，返回此参数。
  result.[N].confidence.{*}
    number    content中各个字段的置信度，取值范围0~1。置信度越大，本次识别的字段的可靠性越高，在统计意义上，置信度越大，准确率越高。置信度由算法给出，不直接等价于字段的准确率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "content": {
        "birth_date": "19xx年8月16日",
        "birthplace": "湖南省衡山县",
        "blood_type": "xxx",
        "education": "初中",
        "ethnicity": "汉",
        "former_name": "xxx",
        "height": "xxx",
        "household_number": "xxx",
        "household_type": "居民家庭户口",
        "householder_relationship": "子",
        "id_card_number": "xxxx",
        "marital_status": "未婚",
        "migrated_to_address": "xxx",
        "migrated_to_city": "xxx",
        "military_service_status": "xxx",
        "name": "张三",
        "occupation": "种情业牛产人员",
        "origin_place": "湖南省衡山县",
        "other_address": "湖南省衡山县",
        "registrar_signature_seal": "xxx",
        "registration_date": "2010年08月30日",
        "religious_belief": "xxx",
        "sex": "男",
        "work_place": "江东村"
      },
      "location": [
        [
          24,
          372
        ],
        [
          528,
          372
        ],
        [
          528,
          738
        ],
        [
          24,
          738
        ]
      ],
      "type": "登记页"
    },
    {
      "content": {
        "address": "湖南省衡山县",
        "community": "xx社区居委会",
        "household_number": "xxxx32467",
        "household_type": "居民家庭户口",
        "householder_name": "张二",
        "issue_date": "2010年08月30日",
        "police_station": "xxx",
        "registrar_signature_seal": "xxx"
      },
      "location": [
        [
          2,
          4
        ],
        [
          502,
          4
        ],
        [
          502,
          367
        ],
        [
          2,
          367
        ]
      ],
      "type": "首页"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "result": {
    "error_code": "AIS.0103",
    "error_msg": "The image size does not meet the requirements."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
