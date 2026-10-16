# SetAuditBackupSwitch

开启/关闭备份

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/audit/{{instance_id}}/backup/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    **参数解释**：
    账户ID。 通过调用IAM服务[查询IAM用户详情]接口获取
    **约束限制**：
    不涉及
    **取值范围**：
    以IAM服务[查询IAM用户详情]接口值为准。
    **默认取值**：
    不涉及
  --instance_id
    required    string    path    **参数解释**：
    实例ID。可通过查询实例列表接口ID字段获取
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --bucket_name
    required    string    body    OBS桶名称
  --cycle
    required    string    body    备份周期
    - PER_DAY：每天
    - PER_WEEK：每周
    - PER_MONTH：每月
    - PER_HOUR：每小时
    - FIVE_MIN：每5分钟
  --mode
    required    string    body    备份模式 
    - AUTO：自动备份
  --status
    required    integer    body    开关状态 
    - 0：关闭 
    - 1：开启
  --trigger_time
    required    string    body    触发时间，yyyy-MM-dd HH:mm:ss
  --bucket_root_path
    optional    string    body    备份根路径
```

## 请求示例

1. 执行 `hcloud DBSS SetAuditBackupSwitch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SetAuditBackupSwitch --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "bucket_root_path": "value",
    "cycle": "value",
    "mode": "value",
    "status": 1,
    "trigger_time": "value"
  },
  "path": {
    "domain_id": "value",
    "instance_id": "value"
  }
}
```

```bash
hcloud DBSS SetAuditBackupSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    操作结果 
    - SUCCESS：成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "SUCCESS"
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
