# UpdateDomainProtectPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号操作保护策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/protect-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    待修改的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --protect_policy.operation_protection
    required    boolean    body    是否开启操作保护，开启为"true"，未开启为"false"。
  --protect_policy.admin_check
    optional    string    body    是否指定人员验证。on为指定人员验证，必须填写scene参数。off为操作员验证。
  --protect_policy.allow_user.manage_accesskey
    optional    boolean    body    是否允许子用户自行管理AK，取值范围true或false。
  --protect_policy.allow_user.manage_email
    optional    boolean    body    是否允许子用户自己修改邮箱，取值范围true或false。
  --protect_policy.allow_user.manage_mobile
    optional    boolean    body    是否允许子用户自己修改电话，取值范围true或false。
  --protect_policy.allow_user.manage_password
    optional    boolean    body    是否允许子用户自己修改密码，取值范围true或false。
  --protect_policy.email
    optional    string    body    操作保护验证指定邮件地址。示例：example@email.com。
  --protect_policy.mobile
    optional    string    body    操作保护验证指定手机号码。示例：0086-123456789。
  --protect_policy.scene
    optional    string    body    操作保护指定人员验证方式，admin_check为on时，必须填写。包括mobile、email。
```

## 请求示例

1. 执行 `hcloud IAM UpdateDomainProtectPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainProtectPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "protect_policy": {
      "admin_check": "value",
      "allow_user": {
        "manage_accesskey": true,
        "manage_email": true,
        "manage_mobile": true,
        "manage_password": true
      },
      "email": "value",
      "mobile": "value",
      "operation_protection": true,
      "scene": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainProtectPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protect_policy.allow_user.manage_accesskey
    boolean    是否允许子用户自行管理AK，取值范围true或false。
  protect_policy.allow_user.manage_email
    boolean    是否允许子用户自己修改邮箱，取值范围true或false。
  protect_policy.allow_user.manage_mobile
    boolean    是否允许子用户自己修改电话，取值范围true或false。
  protect_policy.allow_user.manage_password
    boolean    是否允许子用户自己修改密码，取值范围true或false。
  protect_policy.operation_protection
    boolean    是否开启操作保护，取值范围true或false。
  protect_policy.admin_check
    string    是否指定人员验证。on为指定人员验证，必须填写scene参数。off为操作员验证。
  protect_policy.scene
    string    操作保护指定人员验证方式，admin_check为on时，必须填写。包括mobile、email。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "protect_policy": {
    "admin_check": "off",
    "allow_user": {
      "manage_accesskey": true,
      "manage_email": true,
      "manage_mobile": true,
      "manage_password": false
    },
    "operation_protection": true
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0003",
  "error_msg": "Policy doesn't allow %(actions)s to be performed."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
