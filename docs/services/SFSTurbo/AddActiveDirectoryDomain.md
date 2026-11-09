# AddActiveDirectoryDomain

加入AD域。Active Directory域（简称：AD域）提供统一的身份认证和授权管理。通过将SFS Turbo文件系统的挂载点接入AD域内，您可以在AD域中实现文件系统用户身份的认证管理和文件级别的访问权限控制。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/active-directory-domain`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --dns_server.[N]
    required    array<string>    body    DNS域名IP地址，至少需要一个DNS域名IP地址，至多三个。第一个为主选DNS服务器，其余为备选。
  --domain_name
    required    string    body    域控服务器的域名，在创建域服务器时指定
  --password
    required    string    body    账号对应密码
  --service_account
    required    string    body    服务账号，在创建域服务器时指定，一般默认为administrator
  --system_name
    required    string    body    存储系统在AD域中的名称
  --organization_unit
    optional    string    body    域中包含的一类目录对象如用户、计算机、打印机等资源的总称，加入后将作为其中的一员。若不填，则默认加入到computers组织单元。
  --overwrite_same_account
    optional    boolean    body    如果域控制器中已存在同系统名称的存储系统，开启该选项后，将覆盖原有的存储系统信息。
  --vpc_id
    optional    string    body    vpc的id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo AddActiveDirectoryDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dns_server": [
      {}
    ],
    "domain_name": "SFSTURBO.COM",
    "organization_unit": "computers",
    "overwrite_same_account": true,
    "password": "pwdxxxxxx",
    "service_account": "administrator",
    "system_name": "sfs",
    "vpc_id": "26f6b565-xxxx-XXXX-xxxx-03f0bd975433"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    加入AD域异步任务的id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter domain_name is required and cannot be empty"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
