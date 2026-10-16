# DetectStandardByIdCardImage

使用身份证正反面图片提取姓名和身份证号码，与人脸图片进行三要素身份审核。

- 云服务：IVS（IVS）
- 接口版本：v2
- 请求方式：`POST 01 /v2.0/ivs-standard`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Enterprise-Project-Id
    optional    string    header    企业项目ID。IVS支持通过企业项目管理（EPS）对不同用户组和用户的资源使用，进行分账。
    
    获取方法：进入“[企业项目管理](https://console.huaweicloud.com/eps/?region=cn-north-4#/projects/list)”页面，单击企业项目名称，在企业项目详情页获取Enterprise-Project-Id（企业项目ID）。
    
    企业项目创建步骤请参见用户指南。
    > 说明：
    创建企业项目后，在传参时，有以下三类场景。
    - 携带正确的ID，正常使用IVS服务，账单的企业项目会被分类到企业ID对应的企业项目中。
    - 携带格式正确但不存在的ID，正常使用IVS服务，账单的企业项目会显示对应不存在的企业项目ID。
    - 不携带ID或格式错误ID（包含特殊字符等），正常使用IVS服务，账单的企业项目会被分类到"default"中。
  --data.req_data.[N].crop
    optional    boolean    body    是否允许对入参face_image进行人脸检测及图片裁剪，默认为true，表示允许。
  --data.req_data.[N].detail
    optional    boolean    body    响应参数similarity是否详细显示，默认为false。
    - true表示响应中的similarity为0~1000的小数。
    - false表示响应中的similarity为0~100的整数。
  --data.req_data.[N].face_image
    optional    string    body    现场人像图像数据，使用base64编码，要求base64编码后大小不超过4M。图像各边的像素大小在300到4000之间，支持JPG格式。
  --data.req_data.[N].idcard_image1
    optional    string    body    身份证人像面图像数据，使用base64编码，要求base64编码后大小不超过4M。图像各边的像素大小在300到4000之间，支持JPG格式。
  --data.req_data.[N].idcard_image2
    optional    string    body    身份证国徽面图像数据，使用base64编码，要求base64编码后大小不超过4M。图像各边的像素大小在300到4000之间，支持JPG格式。
  --meta.uuid
    optional    string    body    唯一标识此次请求的ID，用户自定义，不超过64位。
```

## 请求示例

1. 执行 `hcloud IVS DetectStandardByIdCardImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IVS DetectStandardByIdCardImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": {
      "req_data": [
        {
          "crop": true,
          "detail": true,
          "face_image": "value",
          "idcard_image1": "value",
          "idcard_image2": "value"
        }
      ]
    },
    "meta": {
      "uuid": "value"
    }
  }
}
```

```bash
hcloud IVS DetectStandardByIdCardImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta.uuid
    string    唯一标识此次请求的ID，用户自定义，不超过64位。
  result.service_name
    string    子服务名称。
  result.count
    integer    成功的结果数量，与resp_data字段对应。
  result.resp_data.[N].verification_result
    string    审核校验结果：
    "valid"表示身份审核通过；
    "invalid"表示身份审核不通过；
    "nonexistent"表示数据源没有该身份证号码，这种情况一般是被验证人正在办理户籍迁移，或者被验证人是军人或政要。
  result.resp_data.[N].verification_message
    string    审核校验信息，具体参考[校验信息说明](https://support.huaweicloud.com/api-ivs/ivs_02_0017.html)
  result.resp_data.[N].verification_code
    integer    审核校验代码，具体参考[校验信息说明](https://support.huaweicloud.com/api-ivs/ivs_02_0017.html)
  result.resp_data.[N].similarity
    string    人像相识度，取值默认范围为[0,100]，当入参detail为true时，取值范围为[0,1000]。
  result.resp_data.[N].idcard_result.name
    string    身份证上识别的名称。
  result.resp_data.[N].idcard_result.number
    string    身份证号。
  result.resp_data.[N].idcard_result.sex
    string    性别。
  result.resp_data.[N].idcard_result.birth
    string    出生日期。
  result.resp_data.[N].idcard_result.ethnicity
    string    民族。
  result.resp_data.[N].idcard_result.address
    string    地址。
  result.resp_data.[N].idcard_result.issue
    string    发证机关。
  result.resp_data.[N].idcard_result.valid_from
    string    有效起始日期。
  result.resp_data.[N].idcard_result.valid_to
    string    有效结束日期。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta": {
    "uuid": "user_defined"
  },
  "result": {
    "count": 1,
    "resp_data": [
      {
        "idcard_result": {
          "address": "XX省XX市XX区XX街道XX号",
          "birth": "2000-03-06",
          "ethnicity": "汉",
          "issue": "XX省XX市XX区XX派出所",
          "name": "张三",
          "number": "44***********07",
          "sex": "男",
          "valid_from": "2004-08-26",
          "valid_to": "2034-08-26"
        },
        "similarity": "65",
        "verification_code": 1000,
        "verification_message": "Successful certification",
        "verification_result": "valid"
      }
    ],
    "service_name": "ivs-standard"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVS.0003",
  "error_msg": "Some necessary request parameters in req_data is null."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
