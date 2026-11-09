# CreateUser

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)创建IAM用户。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-USER/users`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user.domain_id
    required    string    body    IAM用户所属的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --user.name
    required    string    body    IAM用户名，长度1~64之间，只能包含如下字符：大小写字母、空格、数字或特殊字符（-_.）且不能以数字开头。
  --user.access_mode
    optional    string    body    IAM用户访问方式。
    - default：默认访问模式，编程访问和管理控制台访问。
    - programmatic：编程访问。
    - console：管理控制台访问。
  --user.areacode
    optional    string    body    国家码。必须与手机号同时存在。中国大陆为“0086”。
  --user.description
    optional    string    body    IAM用户描述信息。
  --user.email
    optional    string    body    IAM用户邮箱，需符合邮箱格式，长度小于等于255字符。
  --user.enabled
    optional    boolean    body    是否启用IAM用户。true为启用，false为停用，默认为true。
  --user.password
    optional    string    body    IAM用户密码。
    - 系统默认密码最小长度为6字符，在6-32字符之间支持用户自定义密码长度。
    - 至少包含以下四种字符中的两种： 大写字母、小写字母、数字和特殊字符。
    - 不能包含手机号和邮箱。
    - 必须满足账户设置中密码策略的要求。
  --user.phone
    optional    string    body    IAM用户手机号，纯数字，长度小于等于32字符。必须与国家码同时存在。
  --user.pwd_status
    optional    boolean    body    IAM用户首次登录是否重置密码，当password参数不为空时生效，默认需要重置。
  --user.xuser_id
    optional    string    body    IAM用户在外部系统中的ID。长度小于等于128字符，须与xuser_type同时存在。
    >外部系统指与华为云对接的外部企业管理系统，xaccount_type、xaccount_id、xdomain_type、xdomain_id、xuser_type、xuser_id等参数值，无法在华为云获取，请咨询企业管理员。
  --user.xuser_type
    optional    string    body    IAM用户在外部系统中的类型。长度小于等于64字符。xuser_type如果存在且不等于TenantIdp时，则需要与同一租户中的xaccount_type、xdomain_type校验，须与xuser_id同时存在。
    >外部系统指与华为云对接的外部企业管理系统，xaccount_type、xaccount_id、xdomain_type、xdomain_id、xuser_type、xuser_id等参数值，无法在华为云获取，请咨询企业管理员。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM CreateUser/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreateUser/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user": {
      "access_mode": "default",
      "areacode": "0086",
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "email": "IAMEmail@huawei.com",
      "enabled": true,
      "name": "IAMUser",
      "password": "IAMPassword@",
      "phone": "12345678910",
      "pwd_status": false,
      "xuser_id": "57e9bd87d4394fa380056250a7eb231b",
      "xuser_type": "AGC"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM CreateUser/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  user.access_mode
    string    IAM用户访问方式。
    - default：默认访问模式，编程访问和管理控制台访问。
    - programmatic：编程访问。
    - console：管理控制台访问。
  user.status
    integer    IAM用户状态信息。
  user.pwd_status
    boolean    IAM用户首次登录是否重置密码。
  user.xuser_id
    string    IAM用户在外部系统中的ID。
    >外部系统指与华为云对接的外部企业管理系统，xaccount_type、xaccount_id、xdomain_type、xdomain_id、xuser_type、xuser_id等参数值，无法在华为云获取，请咨询企业管理员。
  user.xuser_type
    string    用户在外部系统中的类型。
    >外部系统指与华为云对接的外部企业管理系统，xaccount_type、xaccount_id、xdomain_type、xdomain_id、xuser_type、xuser_id等参数值，无法在华为云获取，请咨询企业管理员。
  user.description
    string    IAM用户描述信息。
  user.name
    string    IAM用户新用户名，长度1~64之间，只能包含如下字符：大小写字母、空格、数字或特殊字符（-_.）且不能以数字开头。
  user.phone
    string    IAM用户手机号，纯数字，长度小于等于32字符。必须与国家码同时存在。
  user.is_domain_owner
    boolean    IAM用户是否为账号管理员。
  user.domain_id
    string    IAM用户所属账号ID。
  user.enabled
    boolean    是否启用IAM用户。true为启用，false为停用，默认为true。
  user.areacode
    string    国家码。中国大陆为“0086”。
  user.email
    string    IAM用户邮箱。
  user.create_time
    string    IAM用户创建时间。
  user.xdomain_id
    string    运营主体的客户编码。
  user.xdomain_type
    string    运营主体。
  user.id
    string    IAM用户ID。
  user.password_expires_at
    string    密码过期时间（UTC时间），“null”表示密码不过期。
  user.default_project_id
    string    用户默认的项目ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "user": {
    "areacode": "0086",
    "create_time": "2020-01-06T08:05:16.000000",
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "email": "IAMEmail@huawei.com",
    "enabled": true,
    "id": "07664aec578026691f00c003a950b2e3",
    "is_domain_owner": false,
    "name": "IAMUser",
    "password_expires_at": null,
    "phone": "12345678910",
    "pwd_status": false,
    "status": null,
    "xdomain_id": "",
    "xdomain_type": "",
    "xuser_id": "",
    "xuser_type": ""
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
