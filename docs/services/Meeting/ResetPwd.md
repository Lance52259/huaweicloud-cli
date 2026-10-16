# ResetPwd

该接口提供给用户重置密码功能，服务器收到请求，重新设置用户密码并返回结果。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/password/reset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws)[[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk) 接口返回的accessToken。
  --newPwd
    required    string    body    用户新的登录密码。
    密码要求：
    * 长度范围要求8~32
    * 至少包含大小写字母、数字
    * 不能包含3个以上重复字符
    * 密码不能包含与其对应的用户名（不区分大小写）以及逆序的用户名（不区分大小写）
  --user
    required    string    body    用户身份信息（手机号码或邮箱帐号或用户真实帐号）。
  --passWordType
    optional    integer    body    * 1：临时密码，重置完密码后登录Web Portal根据配置可能需要强制修改密码
    * 非1：正式密码，重置完密码后登录Web Portal不需要强制修改密码
```

## 请求示例

1. 执行 `hcloud Meeting ResetPwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ResetPwd --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "newPwd": "value",
    "passWordType": 1,
    "user": "value"
  }
}
```

```bash
hcloud Meeting ResetPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
