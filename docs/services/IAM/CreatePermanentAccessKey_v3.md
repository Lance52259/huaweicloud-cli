# CreatePermanentAccessKey

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)给IAM用户创建永久访问密钥，或IAM用户给自己创建永久访问密钥。

访问密钥（Access Key ID/Secret Access Key，简称AK/SK），是您通过开发工具（API、CLI、SDK）访问华为云时的身份凭证，不用于登录控制台。系统通过AK识别访问用户的身份，通过SK进行签名验证，通过加密签名验证可以确保请求的机密性、完整性和请求者身份的正确性。在控制台创建访问密钥的方式请参见：[访问密钥](https://support.huaweicloud.com/usermanual-ca/zh-cn_topic_0046606340.html) 。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-CREDENTIAL/credentials`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential.user_id
    required    string    body    待创建访问秘钥（AK/SK）的IAM用户ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --credential.description
    optional    string    body    访问密钥描述信息。
```

## 请求示例

```bash
hcloud IAM CreatePermanentAccessKey/v3 --cli-profile=profileName --credential.user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  credential.create_time
    string    创建访问密钥时间。
  credential.access
    string    创建的AK。
  credential.secret
    string    创建的SK。
  credential.status
    string    访问密钥状态。
  credential.user_id
    string    IAM用户ID。
  credential.description
    string    访问密钥描述信息。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "credential": {
    "access": "P83EVBZJMXCYTMUII6IS",
    "create_time": "2020-01-08T06:25:19.014028Z",
    "description": "IAMDescription",
    "secret": "TTqAHPbhWorg9ozx8Dv9MUyzYnOKDppxzHto5g82",
    "status": "active",
    "user_id": "07609fb9358010e21f7bc003751c7c32"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": 400,
    "message": "akSkNumExceed",
    "title": "Bad Request"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
