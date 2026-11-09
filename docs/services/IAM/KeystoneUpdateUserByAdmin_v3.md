# KeystoneUpdateUserByAdmin

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改IAM用户信息。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH /v3/users/{{user_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    待修改信息的IAM用户ID，获取方式请参见：[获取用户ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --user.description
    optional    string    body    IAM用户新描述信息。
  --user.domain_id
    optional    string    body    IAM用户所属账号ID。
  --user.enabled
    optional    boolean    body    是否启用IAM用户。true为启用，false为停用，默认为true。
  --user.name
    optional    string    body    新IAM用户名，长度1~64之间，只能包含如下字符：大小写字母、空格、数字或特殊字符（-_.）且不能以数字开头
  --user.password
    optional    string    body    IAM用户密码。
    - 系统默认密码最小长度为6位字符，在6-32位之间支持用户自定义密码长度。
    - 至少包含以下四种字符中的两种： 大写字母、小写字母、数字和特殊字符。
    - 不能包含手机号和邮箱。
    - 必须满足账户设置中密码策略的要求。
    - 新密码不能与当前密码相同。
  --user.pwd_status
    optional    boolean    body    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM KeystoneUpdateUserByAdmin/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM KeystoneUpdateUserByAdmin/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user": {
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "enabled": true,
      "name": "IAMUser",
      "password": "IAMNewPassword@",
      "pwd_status": true
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM KeystoneUpdateUserByAdmin/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user.pwd_status
    boolean    IAM用户密码状态。true：需要修改密码，false：不需要修改密码。
  user.domain_id
    string    IAM用户所属账号ID。
  user.last_project_id
    string    IAM用户退出系统前，在控制台最后访问的项目ID。
  user.name
    string    IAM用户名。
  user.description
    string    IAM用户描述信息。
  user.password_expires_at
    string    IAM用户密码过期时间（UTC时间），“null”表示密码不过期。
  user.links.self
    string    资源链接地址。
  user.id
    string    IAM用户ID。
  user.enabled
    boolean    IAM用户是否启用。true表示启用，false表示停用，默认为true。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "extra": {
      "description": "IAMDescription",
      "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
      "pwd_status": false
    },
    "id": "07609fb9358010e21f7bc003751c7c32",
    "last_project_id": "065a7c66da0010992ff7c0031e5a5e7d",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/users/07609fb9358010e21f7bc003751c7c32"
    },
    "name": "IAMUser",
    "password_expires_at": null,
    "pwd_status": false
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
