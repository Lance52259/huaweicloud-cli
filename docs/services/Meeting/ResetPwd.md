# ResetPwd

该接口提供给用户重置密码功能，服务器收到请求，重新设置用户密码并返回结果。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/password/reset`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting ResetPwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ResetPwd --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "newPwd": "Huawei123",
    "passWordType": 1,
    "user": "6pn5sq2cd02l828pk01wwy1i"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting ResetPwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
