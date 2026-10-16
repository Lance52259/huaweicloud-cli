# AuthorizeObs

获取上传至OBS桶的临时ak/sk。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/app-warehouse/action/authorize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_file_name
    required    string    body    应用名称,名称需满足如下规则:
    1. 文件名前缀由可见字符和空格组成，且不能为全空格。
    2. 长度范围1~255个字符。
    3. 结尾必须是`.msi`或者`.exe`或者`.zip`或者`.rar`。
```

## 请求示例

```bash
hcloud WorkspaceApp AuthorizeObs --cli-profile=profileName --project_id=value --app_file_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_end_point
    string    访问的服务终端节点。
  bucket_name
    string    存放的桶名称。
  directory
    string    存放目录。
  ak
    string    获取的AK。。
  sk
    string    获取的SK。
  expires_at
    string    AK/SK和securitytoken的过期时间。。
  policy.version
    string    版本号。
  policy.statement.effect
    string    状态(允许、禁用)：
    * `Allow` - 允许
    * `Deny` - 禁用
  policy.statement.action.[N]
    array<string>    可以进行操作的权限合集。
  policy.statement.resource.[N]
    array<string>    允许访问的资源。
  security_token
    string    安全校验token，将所获的AK、SK等信息进行加密后的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ak": "5BJ**********30",
  "bucket_name": "wks-app-test123456",
  "directory": "file/Postman.exe",
  "expires_at": "2020-01-08T03:16:01:599000Z",
  "policy": {
    "statement": {
      "action": [
        "obs:object:putObject",
        "obs:object:deleteObject"
      ],
      "effect": "Allow",
      "resource": [
        "obs:*:*:object:wks-app-test123456/file/Postman.exe"
      ]
    },
    "version": "1.1"
  },
  "security_token": "ggp**********iwi",
  "server_end_point": "https://obs.cn-nor***huaweicloud.com",
  "sk": "2yB**********5gt"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
