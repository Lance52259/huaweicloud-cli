# ListMigprojects

主机迁移服务中可以使用迁移项目来对源端进行项目管理，使用该接口获取当前账户下所有的迁移项目列表。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`GET /v3/migprojects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每一页记录的迁移项目
  --offset
    optional    integer    query    偏移量
```

## 请求示例

```bash
hcloud SMS ListMigprojects --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询到的迁移项目的数量
  migprojects.[N].id
    string    迁移项目ID
  migprojects.[N].name
    string    迁移项目名称
  migprojects.[N].use_public_ip
    boolean    是否使用公网IP迁移
  migprojects.[N].isdefault
    boolean    是否为默认模板
  migprojects.[N].start_target_server
    boolean    迁移后是否启动目的端虚拟机
  migprojects.[N].region
    string    区域名称
  migprojects.[N].speed_limit
    integer    模板中配置的限速信息，单位：Mbps
  migprojects.[N].exist_server
    boolean    迁移项目下是否存在服务器
  migprojects.[N].description
    string    迁移项目描述
  migprojects.[N].type
    string    迁移项目默认迁移类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  migprojects.[N].enterprise_project
    string    迁移项目所属的企业项目名称
  migprojects.[N].syncing
    boolean    是否持续同步
  migprojects.[N].start_network_check
    boolean    是否开启网络质量检测
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 6,
  "migprojects": [
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": true,
      "name": "sms_test",
      "region": "06334e957c80d2642f39c0030856abdb",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "SystemProject",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test_Test",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test002",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
    },
    {
      "description": "",
      "enterprise_project": "default",
      "exist_server": true,
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001",
      "isdefault": false,
      "name": "sms_test003",
      "region": "region",
      "speed_limit": 0,
      "start_target_server": true,
      "type": "MIGRATE_BLOCK",
      "use_public_ip": true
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
