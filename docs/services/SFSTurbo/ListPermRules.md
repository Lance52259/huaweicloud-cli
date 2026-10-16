# ListPermRules

查询文件系统的权限规则列表

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/perm-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --limit
    optional    integer    query    返回的权限规则个数
  --offset
    optional    integer    query    返回的权限规则的偏移量
```

## 请求示例

```bash
hcloud SFSTurbo ListPermRules --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rules.[N].id
    string    权限规格的id
  rules.[N].ip_cidr
    string    授权对象的IP地址或网段
  rules.[N].rw_type
    string    授权对象的读写权限 
    
    - rw：默认选项，以读写的方式共享 
    
    - ro：以只读的方式共享 
    
    - none: 没有权限
  rules.[N].user_type
    string    授权对象的系统用户对文件系统的访问权限。取值如下：
    
    - no_root_squash：客户端使用的是root用户时，映射到NFS服务器的用户依然为root用户。
    
    - root_squash：客户端使用的是root用户时，映射到NFS服务器的用户为NFS的匿名用户（nfsnobody）。
    
    - all_squash：默认选项。所有访问NFS服务器的客户端的用户都映射为匿名用户。'
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
