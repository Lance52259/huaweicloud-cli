# UpdateTemplate

该接口用于用户修改模板信息，目前仅支持审核不通过的短信模板重新修改

- 云服务：MSGSMS（MSGSMS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/msgsms/templates/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud MSGSMS UpdateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSGSMS UpdateTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_id": "value",
    "brackets": "value",
    "flow_status": "value",
    "region": "value",
    "send_country": [
      {}
    ],
    "sign_id": "value",
    "template_content": "value",
    "template_desc": "value",
    "template_name": "value",
    "template_type": "value",
    "universal_template": 1,
    "variable_attributes": [
      {
        "variable_desc": "value",
        "variable_index": 1,
        "variable_type": "value"
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MSGSMS UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
