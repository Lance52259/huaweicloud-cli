# ShowBackupDownloadLink

获取备份下载链接。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups/download-file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    query    备份ID。
  --instance_id
    required    string    query    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
```

## 请求示例

```bash
hcloud DDS ShowBackupDownloadLink --cli-profile=profileName --project_id=value --backup_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  files.[N].name
    string    文件名。
  files.[N].size
    integer    文件大小，单位为KB。
  files.[N].download_link
    string    文件下载链接。
  files.[N].link_expired_time
    string    下载链接过期时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，例如UTC时间偏移显示为+0000。
  files.[N].group_id
    string    组ID。
  files.[N].group_name
    string    组名。
  bucket
    string    OBS桶名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "files": [
    {
      "bucket": "rdsbucket.bucketname",
      "download_link": "https://obs.domainname.com/rdsbucket.username.1/xxxxxx",
      "group_id": "0a33e9802e634713ad6323881388e29dgr02",
      "group_name": "shard_2",
      "link_expired_time": "2018-08-016T10:15:14+0000",
      "name": "c0c9f155c7b7423a9d30f0175998b63bbr02.xxx",
      "size": 2803
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
