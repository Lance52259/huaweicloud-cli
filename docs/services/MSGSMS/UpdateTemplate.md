# UpdateTemplate

该接口用于用户修改模板信息，目前仅支持审核不通过的短信模板重新修改

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/msgsms/templates/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    模板ID
  --app_id
    required    string    body    应用主键ID
  --region
    required    string    body    地域
    1. cn：国内
    2. intl：
  --template_content
    required    string    body    模板内容
  --template_name
    required    string    body    模板名称
  --template_type
    required    string    body    模板类型。只有地域为国内时，该字段有效。支持枚举值：
    1. VERIFY_CODE_TYPE: 验证码类
    2. PROMOTION_TYPE: 推广类
    3. NOTIFY_TYPE: 通知类
  --brackets
    optional    string    body    中括号类型。支持枚举值：
    1. CN: 中文类型
    2. GB: 英文类型
  --flow_status
    optional    string    body    流程状态
    1. Pending: 待提交
    2. Reviewing: 待审核
    3. Disable：停用
  --send_country.[N]
    optional    array<integer>    body    发送国家id列表，只有地域为国际时，该字段有效
  --sign_id
    optional    string    body    签名主键ID，只有地域为国内时，该字段有效
  --template_desc
    optional    string    body    模板描述
  --universal_template
    optional    integer    body    是否为通用模板
    1. 0: 非通用模板
    2. 1: 通用模板
  --variable_attributes.[N].variable_desc
    optional    string    body    变量说明，当变量类型为TEXT时，必填
  --variable_attributes.[N].variable_index
    optional    integer    body    变量索引，对应模板内容变量索引
  --variable_attributes.[N].variable_type
    optional    string    body    变量类型，目前支持：PHONE|CHARDIGIT|DATETIME|MONEY|TEXT|NEWTEXT|LONGTEXT
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud MSGSMS UpdateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS UpdateTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_id": "9e61f59c-1a6b-4ee5-9651-5bca450694b3",
    "brackets": "GB",
    "flow_status": "Pending",
    "region": "cn",
    "send_country": [
      {}
    ],
    "sign_id": "******10-c3fb-427e-965c-a98ae844c5bd",
    "template_content": "test",
    "template_desc": "test",
    "template_name": "auto_test789",
    "template_type": "NOTIFY_TYPE",
    "universal_template": 0,
    "variable_attributes": [
      {
        "variable_desc": "test",
        "variable_index": 1,
        "variable_type": "TEXT"
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MSGSMS UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板主键ID
  template_name
    string    模板名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
