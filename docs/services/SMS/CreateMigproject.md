# CreateMigproject

新建迁移项目。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`POST /v3/migprojects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    迁移项目名称
  --region
    required    string    body    区域名称
  --type
    required    string    body    迁移项目类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  --description
    optional    string    body    迁移项目描述
  --enterprise_project
    optional    string    body    企业项目名称
  --exist_server
    optional    boolean    body    是否是已经存在的服务器
  --isdefault
    optional    boolean    body    是否为默认模板
  --speed_limit
    optional    integer    body    限制迁移速率，单位：Mbps。0表示不限速
  --start_network_check
    optional    boolean    body    是否启动网络质量检测
  --start_target_server
    optional    boolean    body    迁移后是否启动目的端虚拟机
  --syncing
    optional    boolean    body    首次复制或者同步后 是否继续持续同步
  --use_public_ip
    optional    boolean    body    是否使用公网IP迁移
```

## 请求示例

1. 执行 `hcloud SMS CreateMigproject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS CreateMigproject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project": "value",
    "exist_server": true,
    "isdefault": true,
    "name": "value",
    "region": "value",
    "speed_limit": 1,
    "start_network_check": true,
    "start_target_server": true,
    "syncing": true,
    "type": "value",
    "use_public_ip": true
  }
}
```

```bash
hcloud SMS CreateMigproject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建迁移项目返回的新添加的迁移项目的id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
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
