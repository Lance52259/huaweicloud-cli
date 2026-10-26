# SetOffSiteBackupPolicy

设置跨区域备份策略。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/offsite-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --policy_para.backup_type
    required    string    body    指定备份的类型。
    
    SQL Server仅支持设置为“all”。
    
    取值如下：
    
    - auto：自动全量备份。
    - incremental：自动增量备份。
    - all：同时设置所有备份类型。
      - MySQL：同时设置自动全量和自动增量备份。
      - SQL Server：同时设置自动全量、自动增量备份和手动备份。
  --policy_para.destination_project_id
    required    string    body    设置跨区域备份策略的目标project ID。
  --policy_para.destination_region
    required    string    body    设置跨区域备份策略的目标区域ID。
  --policy_para.keep_days
    required    integer    body    备份文件可以保存的天数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SetOffSiteBackupPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetOffSiteBackupPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy_para": {
      "backup_type": "value",
      "destination_project_id": "value",
      "destination_region": "value",
      "keep_days": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS SetOffSiteBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resp": "successful"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
