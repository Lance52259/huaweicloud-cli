# ListAuditBackupInfo

获取所有备份信息

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/audit/{{instance_id}}/backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --page
    required    integer    body    当前页码
  --size
    required    integer    body    分页大小
  --end_time
    optional    string    body    结束时间
  --start_time
    optional    string    body    开始时间,yyyy-MM-dd HH:mm:ss
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DBSS ListAuditBackupInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS ListAuditBackupInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "2025-07-11 03:00:00",
    "page": 1,
    "size": 10,
    "start_time": "2025-07-10 03:00:00"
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
hcloud DBSS ListAuditBackupInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].backup_task_fail_reason
    string    备份失败原因
  data_list.[N].backup_time
    string    备份时间，yyyy-MM-dd HH:mm:ss
  data_list.[N].deleted
    boolean    标记删除
  data_list.[N].end_time
    string    备份结束时间，yyyy-MM-dd HH:mm:ss
  data_list.[N].file_size
    integer    文件大小
  data_list.[N].file_size_unit
    string    文件大小单位
    - Byte：Byte
    - KB：kb
    - MB：mb
    - GB：gb
  data_list.[N].id
    string    备份ID
  data_list.[N].mode
    string    备份方式
    - AUTO：自动备份
  data_list.[N].name
    string    备份名称
  data_list.[N].percentage
    integer    备份进度
  data_list.[N].progress
    string    进度
    - CLEAN_AFTER_FAILED：清理失败
    - DELETING：删除中
    - DELETED：已删除
    - DELETE_FAIL：删除失败
    - RESTORING_WAITING：恢复等待中
    - RESTORING：恢复中
    - RESTORED：已恢复
    - RESTORE_FAIL：恢复失败
    - BACKUP_WAITING：等待备份
    - FILE_UPLOAD_WAITING：等待上传备份文件
    - FILE_UPLOADING：上传中
    - AUTO_BACKUPING：自动备份中
    - AUTO_BACKUPED：自动备份结束
    - AUTO_BACKUP_FAIL：自动备份失败
    - MANUAL_BACKUPING：手动备份中
    - MANUAL_BACKUPED：手动备份结束
    - MANUAL_BACKUP_FAIL：手动备份失败
    - ISAP_WAITING：ISAP等待备份
    - ISAP_BACKUPING：ISAP备份中
    - ISAP_BACKUPED：ISAP备份成功
    - ISAP_BACKUP_FAIL：ISAP备份失败
    - ISAP_FILE_UPLOAD_WAITING：ISAP等待上传备份文件
    - ISAP_FILE_UPLOADING：ISAP上传中
  data_list.[N].restore_task_fail_reason
    string    还原失败原因
  data_list.[N].sha256
    string    文件SHA256
  data_list.[N].start_time
    string    备份开始时间,yyyy-MM-dd HH:mm:ss
  total_num
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "backup_task_fail_reason": null,
      "backup_time": "2025-08-20 16:30:00",
      "deleted": false,
      "end_time": "2025-08-20 15:59:59",
      "file_size": 20,
      "file_size_unit": "Byte",
      "id": "XwRQyJgBhN3UjKKc3yhJ",
      "mode": "AUTO",
      "name": "auto_backup_20250820-00_00~23_59",
      "percentage": 0,
      "progress": "RESTORED",
      "restore_task_fail_reason": null,
      "sha256": "59869db34853933b239f1e2219cf7d431da006aa919635478511fabbfc8849d2",
      "start_time": "2025-08-19 16:00:00"
    }
  ],
  "total_num": 1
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
