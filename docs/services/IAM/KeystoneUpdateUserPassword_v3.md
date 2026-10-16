# KeystoneUpdateUserPassword

该接口可以用于IAM用户修改自己的密码。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3/users/{{user_id}}/password`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    待修改密码的IAM用户ID，获取方式请参见：[获取用户ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --user.original_password
    required    string    body    IAM用户的原密码。
  --user.password
    required    string    body    IAM用户的新密码。
    - 系统默认密码最小长度为6位字符，在6-32位之间支持用户自定义密码长度。
    - 至少包含以下四种字符中的两种： 大写字母、小写字母、数字和特殊字符。
    - 不能包含手机号和邮箱。
    - 必须满足用户所属账号的[密码策略](https://support.huaweicloud.com/usermanual-iam/iam_01_0607.html)要求。
    - 新密码不能与当前密码相同。
```

## 请求示例

```bash
hcloud IAM KeystoneUpdateUserPassword/v3 --cli-profile=profileName --user_id=value --user.original_password=value --user.password=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
