# UpdatePwd

企业成员通过该接口提供用户修改密码功能，服务器收到请求，修改用户密码并返回结果。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/password`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws)[[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk) 接口返回的accessToken。
  --account
    required    string    body    帐号，必须是携带域名的帐号。
  --newPwd
    required    string    body    用户新的登录密码。
    密码要求：
    * 长度范围要求8~32
    * 至少包含两种字符类型：小写字母、大写字母、数字、特殊字符（` ~ ! @ # $ % ^ & * ( ) - _ = + \ | [ { } ] ; : " ,' < . > / ?）
    * 旧密码和新密码不能相同
    * 上次修改密码后5分钟内不能更新密码
    * 不能与最近使用的旧密码相同
    * 不能包含3个以上重复字符
    * 密码不能包含与其对应的用户名（不区分大小写）以及逆序的用户名（不区分大小写）
    * 新密码与旧密码之间允许的最少不相同字符数为2个
  --oldPwd
    required    string    body    用户旧的登录密码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdatePwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdatePwd --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account": "3h1j64307qup927xd96xx90lv329er7809v0521l5071377nxr951n43q59t1e0s",
    "newPwd": "Huawei123",
    "oldPwd": "Qdjtufjwr4$4"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdatePwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
