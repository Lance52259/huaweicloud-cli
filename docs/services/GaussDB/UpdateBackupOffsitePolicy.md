# UpdateBackupOffsitePolicy

设置跨区备份策略。

- 云服务：GaussDB（GaussDB）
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
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --backup_policy.destination_project_id
    required    string    body    设置跨区域备份策略的目标project ID。
    
      租户在某一Region下的project ID。                          
    
      获取方法请参见[获取项目ID](https://support.huaweicloud.com/api-taurusdb/taurusdb_10_0004.html)。
  --backup_policy.destination_region
    required    string    body    设置跨区域备份策略的目标区域。
  --backup_policy.keep_days
    required    integer    body    指定已生成的备份文件可以保存的天数。
    
    取值范围：1～1825。
  --backup_policy.open_auto_backup
    required    boolean    body    是否开启跨区域全量备份。
    - true：开启跨区域全量备份。
    - false：关闭跨区域全量备份。
  --backup_policy.open_incremental_backup
    required    boolean    body    是否开启跨区域增量备份。
    - true：开启跨区域增量备份，当open_auto_backup开启时才可以开启。
    - false：关闭跨区域增量备份。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB UpdateBackupOffsitePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB UpdateBackupOffsitePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_policy": {
      "destination_project_id": "value",
      "destination_region": "value",
      "keep_days": 1,
      "open_auto_backup": true,
      "open_incremental_backup": true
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
hcloud GaussDB UpdateBackupOffsitePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
