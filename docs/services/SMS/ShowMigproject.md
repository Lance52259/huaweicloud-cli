# ShowMigproject

查询指定ID的迁移项目详情。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/migprojects/{{mig_project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --mig_project_id
    required    string    path    迁移项目ID
```

## 请求示例

```bash
hcloud SMS ShowMigproject --cli-profile=profileName --mig_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    迁移项目名称，只能由中文字符、英文字母、数字、下划线、短横线组成
  description
    string    迁移项目描述
  isdefault
    boolean    是否为默认模板
  region
    string    区域名称
  start_target_server
    boolean    迁移后是否启动目的端虚拟机
  speed_limit
    integer    限制迁移速率，单位：Mbps
  use_public_ip
    boolean    是否使用公网IP迁移
  exist_server
    boolean    是否是已经存在的服务器
  type
    string    迁移项目类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  enterprise_project
    string    企业项目名称
  syncing
    boolean    首次复制或者同步后 是否继续持续同步
  start_network_check
    boolean    是否启动网络质量检测
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "isdefault": true,
  "name": "456",
  "region": null,
  "speed_limit": 0,
  "start_target_server": false,
  "use_public_ip": true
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
