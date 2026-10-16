# DownloadBackup

获取备份下载链接。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backup-files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --backup_id
    required    string    query    备份ID。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss DownloadBackup --cli-profile=profileName --project_id=value --backup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  files.[N].name
    string    文件名称。
  files.[N].size
    integer    文件大小。
  files.[N].download_link
    string    下载链接。
  files.[N].link_expired_time
    string    链接过期时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  bucket
    string    桶名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980",
  "files": [
    {
      "download_link": "https://{endpoint}/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/roach/20210923_194842/roach_master_updated.metadata?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1651044438\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=%2FLvgkkV6cmTUo897wPGb35lYASo%3D",
      "link_expired_time": "2018-08-06T12:41:14+0800",
      "name": "078ed4ac3c00d4ac1fd0c00fe39354bf_948249a358984ebe83cb6b2f380ad190in14/Snapshot/roach/20210923_194842/roach_master_updated.metadata",
      "size": 2803
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
