# ListBackupFileLinks

获取指定实例的备份文件下载链接，下载备份文件。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/backups/{{backup_id}}/links`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份记录ID。
  --instance_id
    required    string    path    实例ID。
  --expiration
    required    integer    body    设置URL的有效期，必须在5分钟和24小时之内，单位为秒。
```

## 请求示例

```bash
hcloud DCS ListBackupFileLinks --cli-profile=profileName --project_id=value --backup_id=value --instance_id=value --expiration=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  file_path
    string    OBS桶内文件路径。
  bucket_name
    string    OBS桶名。
  links.[N].file_name
    string    备份文件名称。
  links.[N].link
    string    备份文件下载链接地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "bucket5da9cf3bfabc4cae9023695b934e5e2b",
  "file_path": "42489641-23c4-4855-bc89-befc85e2b7f7/ddfe5f66-a965-43ff-aec7-f3b489dc071b/",
  "links": [
    {
      "file_name": "redis_192.168.63.250_6379_10923-16383_20190820211816.rdb",
      "link": "https://bucket5da9cf3bfabc4cae9023695b934e5e2b.obs.cn-east-2.myhuaweicloud.com:443/42489641-23c4-4855-bc89-befc85e2b7f7/ddfe5f66-a965-43ff-aec7-f3b489dc071b/redis_192.168.63.250_6379_10923-16383_20190820211816.rdb?AWSAccessKeyId=VD8CEQNG8VMQODUAAM0D\u0026Expires=1566308915\u0026Signature=s3I%2BrLbo%2BFZw%2BUsjVere%2FOQdKEg%3D"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
