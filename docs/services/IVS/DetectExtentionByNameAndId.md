# DetectExtentionByNameAndId

使用姓名、身份证号码二要素进行身份审核。身份验证时，传入的数据为身份证信息。提取身份证信息时，可以使用身份证正反面图片，也可以直接输入姓名、身份证号文本。

- 云服务：IVS（IVS）
- 接口版本：v2
- 请求方式：`POST 02 /v2.0/ivs-idcard-extention`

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
  --data.req_data.[N].verification_id
    optional    string    body    被验证人的身份证号码。
  --data.req_data.[N].verification_name
    optional    string    body    被验证人的姓名。
  --meta.uuid
    optional    string    body    唯一标识此次请求的ID，用户自定义，不超过64位。
```

## 请求示例

1. 执行 `hcloud IVS DetectExtentionByNameAndId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IVS DetectExtentionByNameAndId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "data": {
      "req_data": [
        {
          "verification_id": "value",
          "verification_name": "value"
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
hcloud IVS DetectExtentionByNameAndId --cli-profile=profileName --cli-jsonInput=request.json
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
        "verification_code": 1000,
        "verification_message": "Successful certification",
        "verification_result": "valid"
      }
    ],
    "service_name": "ivs-idcard-extention"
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
