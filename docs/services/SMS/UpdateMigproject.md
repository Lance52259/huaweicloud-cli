# UpdateMigproject

更新迁移项目的信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/migprojects/{{mig_project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --mig_project_id
    required    string    path    迁移项目ID
  --description
    optional    string    body    迁移项目描述
  --enterprise_project
    optional    string    body    企业项目名称
  --exist_server
    optional    boolean    body    是否是已经存在的服务器
  --isdefault
    optional    boolean    body    是否为默认模板
  --name
    optional    string    body    迁移项目名称，只能由中文字符、英文字母、数字、下划线、短横线组成
  --region
    optional    string    body    区域名称
  --speed_limit
    optional    integer    body    限制迁移速率，单位：Mbps
  --start_network_check
    optional    boolean    body    是否启动网络质量检测
  --start_target_server
    optional    boolean    body    迁移后是否启动目的端虚拟机
  --syncing
    optional    boolean    body    首次复制或者同步后 是否继续持续同步
  --type
    optional    string    body    迁移项目类型
    MIGRATE_BLOCK:块级迁移
    MIGRATE_FILE:文件级迁移
  --use_public_ip
    optional    boolean    body    是否使用公网IP迁移
```

## 请求示例

1. 执行 `hcloud SMS UpdateMigproject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateMigproject --skeleton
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
  },
  "path": {
    "mig_project_id": "value"
  }
}
```

```bash
hcloud SMS UpdateMigproject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    修改默认迁移项目信息成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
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
