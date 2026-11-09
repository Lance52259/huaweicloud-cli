# UpdateScript

修改作业脚本：自定义脚本。
约束条件：
脚本名称：同一租户下，脚本名称不能重复，最大字符64个字符，支持中文+字母+数字+下划线。
脚本内容最大4096个字符。
脚本参数个数最多20个。
脚本描述：最大256个字符。
单个参数的参数名称 64个字符，只支持字母+数字+下划线。
单个参数的值最大1024个字符，正则表达式如下：^((?!.{2,})[a-zA-Z0-9_-/.*\x20?:",=+@\[{]}])*$。
修改的脚本如果有审批人，在修改之后，需要再次选择审批人，查询审批

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/job/scripts/{{script_uuid}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --script_uuid
    required    string    path    脚本uuid
  --content
    required    string    body    脚本内容
  --description
    required    string    body    脚本描述
  --properties.protocol
    optional    string    body    审批消息通知协议，用于通知审批人
    DEFAULT：默认
    SMS：短信
    EMAIL：邮件
    DING_TALK：钉钉
    WE_LINK：welink
    WECHAT:微信
    CALLNOTIFY：语言
    NOT_TO_NOTIFY：不通知
  --properties.reviewers.[N].reviewer_id
    optional    string    body    审批人ID（IAM用户Id）
  --properties.reviewers.[N].reviewer_name
    optional    string    body    审批人名称（IAM用户名）
  --properties.risk_level
    optional    string    body    风险等级
    LOW:低风险
    MEDIUM:中风险
    HIGH:高风险
  --properties.version
    optional    string    body    脚本版本号
  --script_params.[N].param_description
    optional    string    body    参数描述
  --script_params.[N].param_name
    optional    string    body    参数名仅支持字母、数字以及下划线
  --script_params.[N].param_order
    optional    integer    body    该参数已废弃，传入该参数不会生效。
  --script_params.[N].param_value
    optional    string    body    1.参数长度为1-4096位
    2.可以包含大写字母、小写字母、数字及特殊字符(_-/.* ?:",=+@#\[{]})
    3.禁止出现连续'.'
  --script_params.[N].sensitive
    optional    boolean    body    是否是敏感参数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "echo ${value}",
    "description": "修改脚本时的描述信息",
    "properties": {
      "protocol": "WECHAT",
      "reviewers": [
        {
          "reviewer_id": "e99a6f27cfe7497084ac9c07bfa573d7",
          "reviewer_name": "test"
        }
      ],
      "risk_level": "LOW",
      "version": "v1.0.0"
    },
    "script_params": [
      {
        "param_description": "测试参数",
        "param_name": "value",
        "param_order": 0,
        "param_value": "test",
        "sensitive": false
      }
    ]
  },
  "path": {
    "script_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    被修改脚本的script_uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "SC2023110211155901a787af4"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
