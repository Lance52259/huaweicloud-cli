# UpdateMigproject

更新迁移项目的信息。

- 云服务：SMS（SMS）
- 接口版本：v3
- 请求方式：`PUT /v3/migprojects/{{mig_project_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SMS UpdateMigproject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMS UpdateMigproject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "enterprise_project": "string",
    "exist_server": true,
    "isdefault": true,
    "name": "string",
    "region": "string",
    "speed_limit": 0,
    "start_network_check": true,
    "start_target_server": true,
    "syncing": true,
    "type": "MIGRATE_BLOCK",
    "use_public_ip": true
  },
  "path": {
    "mig_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMS UpdateMigproject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    修改默认迁移项目信息成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{}"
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
