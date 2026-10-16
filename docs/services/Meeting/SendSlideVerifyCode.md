# SendSlideVerifyCode

该接口提供发送滑块验证码。服务器收到请求，返回抠图以及抠图后的原图等结果。需要在前台界面显示出抠图以及抠图后的原图，用户通过滑块操作来匹配图形。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/auth/slideverifycode/send`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clientType
    required    integer    body    登录客户端类型。
    * 0：Web客户端类型
    * 5：cloudlink pc
    * 6：cloudlink mobile
  --user
    required    string    body    用户身份信息（手机号码或邮箱帐号或用户真实帐号）。
  --checkType
    optional    integer    body    校验类型。默认值：0。
    * 0：登录
    * 1：忘记密码
```

## 请求示例

```bash
hcloud Meeting SendSlideVerifyCode --cli-profile=profileName --clientType=1 --user=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  shadowImage
    string    抠出图形后的原背景图。通过“data:url”方式来定义图片。
  cutImage
    string    抠出的图形。
  pointY
    integer    抠出图形的Y轴座标。
  token
    string    验证码Token字符串。
  expire
    integer    验证码有效时间，单位：秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cutImage": "data:image/png;base64,...",
  "expire": 60,
  "pointY": 28,
  "shadowImage": "data:image/png;base64,...",
  "token": "8gzNGRyCbe1Qu7T2YJfRtjHDdhAZdQIN7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
