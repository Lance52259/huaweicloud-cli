# ListErrorServers

主机迁移过程中可能发生错误，使用该接口可以批量查询迁移过程中出现错误的源端服务器信息，以及它们的错误信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/errors`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --offset
    required    integer    query    偏移量
  --enterprise_project_id
    optional    string    query    需要查询的企业项目ID
  --limit
    optional    integer    query    每一页记录的错误数量
```

## 请求示例

```bash
hcloud SMS ListErrorServers --cli-profile=profileName --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    迁移过程中发生错误的源端数量
  migration_errors.[N].error_json
    string    保存错误信息的json字符串
  migration_errors.[N].host_name
    string    主机名称（从用户系统获取，可能为空）
  migration_errors.[N].name
    string    源端在主机迁移服务中的名称
  migration_errors.[N].source_id
    string    源端服务器ID
  migration_errors.[N].source_ip
    string    源端服务器的ip
  migration_errors.[N].target_ip
    string    目的端服务器的ip
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "migration_errors": [
    {
      "error_json": "{\"error_code\":\"SMS.1302\",\"error_param\":\"[\\\"/\\\", \\\"/mnt/vdb1\\\"]\"}",
      "host_name": null,
      "name": "sms-ubuntu",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.235",
      "target_ip": null
    },
    {
      "error_json": "{\"error_param\":\"[\\\"192.168.0.1\\\"]\",\"error_code\":\"SMS.2802\"}",
      "host_name": "sms-win08",
      "name": "sms-win08",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.163",
      "target_ip": null
    },
    {
      "error_json": "{\"error_code\":\"SMS.1114\",\"error_param\":\"[]\"}",
      "host_name": "sms-win16",
      "name": "sms-win16",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.0.154",
      "target_ip": null
    },
    {
      "error_json": "{\"error_code\":\"SMS.3805\",\"error_param\":\"[]\"}",
      "host_name": null,
      "name": "sms-centos",
      "source_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "source_ip": "192.168.77.77",
      "target_ip": null
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
