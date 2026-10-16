# ShowBackupDownloadLink

获取备份下载链接

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/graphs/{{graph_id}}/backup-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --backup_id
    required    string    query    备份ID
```

## 请求示例

```bash
hcloud GES ShowBackupDownloadLink/v2 --cli-profile=profileName --project_id=value --graph_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket
    string    文件所在的桶名。
  files.[N].name
    string    文件名
  files.[N].size
    integer    文件大小，单位：KB。
  files.[N].download_link
    string    文件下载链接。
  files.[N].link_expired_time
    string    下载链接过期时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "rdsbucket.bucketname",
  "files": [
    {
      "download_link": "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
      "link_expired_time": "2018-08-016T10:15:14+0800",
      "name": "43e4feaab48f11e89039fa163ebaa7e4br01.xxx",
      "size": 2803
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7006",
  "error_msg": "The underlying graph engine has internal error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
