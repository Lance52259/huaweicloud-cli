# DeleteLdapConfig

删除LDAP配置。


- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/ldap`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
```

## 请求示例

```bash
hcloud SFSTurbo DeleteLdapConfig --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId
    string    LDAP异步任务的id。可通过查询job的状态详情接口查询job的执行状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_Id": "72362dxxxxa04d419dbd5e6d9fe5xxxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "Invalid rule id"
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
