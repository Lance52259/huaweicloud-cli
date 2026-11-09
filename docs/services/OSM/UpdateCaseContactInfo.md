# UpdateCaseContactInfo

修改联系方式

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`PUT /v2/servicerequest/cases/{{case_id}}/contact-info`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --case_id
    required    string    path    工单id
  --area_code
    optional    string    body    国家码
  --extension_map.{*}
    optional    object    body    扩展参数
  --group_id
    optional    string    body    华为云IAM组id，操作查询同组其他工单时，该id必传
  --remind_mail
    optional    string    body    联系邮箱
  --remind_mobile
    optional    string    body    联系手机号
  --remind_time
    optional    string    body    联系时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OSM UpdateCaseContactInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM UpdateCaseContactInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "area_code": "string",
    "extension_map": {
      "{*}": "value"
    },
    "group_id": "string",
    "remind_mail": "string",
    "remind_mobile": "string",
    "remind_time": "string"
  },
  "path": {
    "case_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OSM UpdateCaseContactInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
