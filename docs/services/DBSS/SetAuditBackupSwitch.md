# SetAuditBackupSwitch

开启/关闭备份

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/audit/{{instance_id}}/backup/switch`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS SetAuditBackupSwitch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS SetAuditBackupSwitch --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bucket_name": "cbh-ynf",
    "bucket_root_path": "/test",
    "cycle": "PER_HOUR",
    "mode": "AUTO",
    "status": 0,
    "trigger_time": "2025-08-05 09:52:41"
  },
  "path": {
    "domain_id": "value",
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DBSS SetAuditBackupSwitch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
