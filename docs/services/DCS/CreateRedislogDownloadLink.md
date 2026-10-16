# CreateRedislogDownloadLink

获取日志下载链接。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/redislog/{{id}}/links`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    日志的唯一ID，来自于查询运行日志查询接口
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS CreateRedislogDownloadLink --cli-profile=profileName --project_id=value --id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    日志id
  backup_id
    string    后台任务id
  link
    string    日志下载链接，默认有效时间为24小时
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup_id": "3ea6ce21-048e-447a-83c3-3fb004b88439",
  "id": "3ea6ce21-048e-447a-83c3-3fb004b88439",
  "link": "https://bucketxxxxx.obs.cn-north-4.myhuaweicloud.com:443/xxxxx/redis_192.168.x.x_2021-04-16.log?AWSAccessKeyId=xxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
