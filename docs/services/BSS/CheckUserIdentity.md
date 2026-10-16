# CheckUserIdentity

客户注册时可检查客户的登录名称、手机号或者邮箱是否可以用于注册。

>![](public_sys-resources/icon-note.gif) **说明：** 
>针对校验手机号场景，目前仅支持校验手机号注册数量是否超过上限。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`POST /v2/partners/sub-customers/users/check-identity`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --search_type
    required    string    body    校验类型。该参数必填，email：邮箱 mobile：手机号 name：登录名称|
  --search_value
    required    string    body    校验内容。该参数必填，且只允许最大长度64的字符串。手机号需符合正则表达式 ^\d{4}-\d+$；包括国家码，以00开头，格式：00XX-XXXXXXXX。目前手机号仅支持以86开头的国家码。邮箱需为含有@的正确格式的完整邮箱地址。登录名称需符合正则表达式^([a-zA-Z-]([a-zA-Z0-9_-]){4,31})$，长度5-32；不能以“op_”或“shadow_”开头且不能全为数字，且只能以字母（不区分大小写）或者-开头。
```

## 请求示例

```bash
hcloud BSS CheckUserIdentity --cli-profile=profileName --search_type=value --search_value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    状态码。具体请参考状态码。
  error_msg
    string    错误描述信息。
  check_result
    string    是否可以继续注册。该参数非必填，且只允许字符串,available: 该登录名称/手机号/邮箱可以继续注册,used_by_user: 该登录名称/手机号/邮箱不可以继续注册|
  mobile_remain_available_num
    integer    手机号剩余可注册客户数量。该参数非必填，只有search_type=mobile时，该字段才返回值。表示可以继续使用该手机号注册客户的数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_result": "available",
  "error_code": "CBC.0000",
  "error_msg": "success",
  "mobile_remain_available_num": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
