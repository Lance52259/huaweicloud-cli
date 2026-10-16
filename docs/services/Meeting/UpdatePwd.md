# UpdatePwd

企业成员通过该接口提供用户修改密码功能，服务器收到请求，修改用户密码并返回结果。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/acs/password`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting UpdatePwd --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdatePwd --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account": "value",
    "newPwd": "value",
    "oldPwd": "value"
  }
}
```

```bash
hcloud Meeting UpdatePwd --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
