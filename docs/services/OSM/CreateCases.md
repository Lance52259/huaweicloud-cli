# CreateCases

创建工单

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2/servicerequest/cases`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言环境，值为通用的语言描述字符串，比如zh-cn等，默认为zh-cn。
    
    会根据语言环境对应展示一些国际化的信息，比如工单类型名称等。
  --X-Site
    optional    integer    header    对接站点信息。
    
    0（中国站） 1（国际站），不填的话默认为0。
  --X-Time-Zone
    optional    string    header    环境时区，值为通用的时区描述字符串，比如GMT+8等，默认为GMT+8。
    
    涉及时间的数据会根据环境时区处理。
  --x-email-verifiedid
    optional    string    header    邮件验证序列号id，如果是非注册联系方式则必填，通过"查询已验证的列表"接口查询获取
  --x-phone-verifiedid
    optional    string    header    手机验证序列号id，如果是非注册联系方式则必填，通过"查询已验证的列表"接口查询获取
  --business_type_id
    required    string    body    工单问题类型，通过"查询问题类型列表"接口获取
  --simple_description
    required    string    body    问题描述
  --source_id
    required    string    body    工单来源，当前固定为83aeb0f2834c4df49826c781d32a963e
  --accessory_ids.[N]
    optional    array<string>    body    附件id列表，"上传附件"接口返回的id
  --area_code
    optional    string    body    国家码
  --extends_map.{*}
    optional    object    body    附加参数
  --extension_map.{*}
    optional    object    body    扩展参数
  --incident_sub_type_id
    optional    string    body    工单子类，通过"查询工单类目列表"接口获取
  --product_category_id
    optional    string    body    工单产品类型，通过"查询工单类目列表"接口获取
  --project_id
    optional    string    body    项目id
  --region_id
    optional    string    body    区域ID，根据business_type_id对应工单类型是5则必填，通过"查询问题类型列表"查看
  --remind_mail
    optional    string    body    提醒邮箱
  --remind_mobile
    optional    string    body    提醒手机号
  --remind_time
    optional    string    body    提醒时间，如果是任意时间传0，如果是指定时间，传客户首选项对应时区的时间，比如09:00-18:00
  --severity_id
    optional    string    body    严重性id，通过"查询问题严重性列表"接口获取
  --verify_code
    optional    string    body    验证码，如果是非注册联系方式，需要通过"获取验证码"获取验证码
```

## 请求示例

1. 执行 `hcloud OSM CreateCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM CreateCases --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accessory_ids": [
      {}
    ],
    "area_code": "value",
    "business_type_id": "value",
    "extends_map": {
      "{*}": "value"
    },
    "extension_map": {
      "{*}": "value"
    },
    "incident_sub_type_id": "value",
    "product_category_id": "value",
    "project_id": "value",
    "region_id": "value",
    "remind_mail": "value",
    "remind_mobile": "value",
    "remind_time": "value",
    "severity_id": "value",
    "simple_description": "value",
    "source_id": "value",
    "verify_code": "value"
  }
}
```

```bash
hcloud OSM CreateCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  incident_id
    string    工单id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "incident_id": "123"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
