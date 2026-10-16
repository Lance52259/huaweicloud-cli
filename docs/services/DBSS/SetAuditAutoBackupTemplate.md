# SetAuditAutoBackupTemplate

设置备份配置信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/audit/{{instance_id}}/backup/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud DBSS SetAuditAutoBackupTemplate --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bucket_name
    string    OBS桶名称
  bucket_root_path
    string    OBS备份根路径
  cycle
    string    周期
    - PER_DAY：每天
    - PER_WEEK：每周
    - PER_MONTH：每月
    - PER_HOUR：每小时
    - FIVE_MIN：每5分钟
  latest_backup_time
    string    最近备份时间
  status
    integer    备份开关 
    - 0：关闭 
    - 1：开启
  trigger_time
    string    触发时间
  triggered
    boolean    是否已触发
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "cbh-ynf",
  "bucket_root_path": "/dbss",
  "cycle": "PER_HOUR",
  "latest_backup_time": null,
  "status": 1,
  "trigger_time": "2025-08-21 02:15:44",
  "triggered": false
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
