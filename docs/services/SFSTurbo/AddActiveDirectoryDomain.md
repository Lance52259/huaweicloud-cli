# AddActiveDirectoryDomain

加入AD域。Active Directory域（简称：AD域）提供统一的身份认证和授权管理。通过将SFS Turbo文件系统的挂载点接入AD域内，您可以在AD域中实现文件系统用户身份的认证管理和文件级别的访问权限控制。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/active-directory-domain`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud SFSTurbo AddActiveDirectoryDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dns_server": [
      {}
    ],
    "domain_name": "value",
    "organization_unit": "value",
    "overwrite_same_account": true,
    "password": "value",
    "service_account": "value",
    "system_name": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo AddActiveDirectoryDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
