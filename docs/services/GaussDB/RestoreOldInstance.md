# RestoreOldInstance

备份恢复到当前实例或已有实例。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/restore`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --source_instance_id
    required    string    body    源实例ID。
  --target_instance_id
    required    string    body    目标实例ID。
  --type
    required    string    body    表示恢复方式，枚举值：
    - backup：表示使用备份文件恢复，按照此方式恢复时，当"type"字段为非必选时，"backup_id"必选。
    - timestamp：表示按时间点恢复，按照此方式恢复时，当"type"字段必选时，"restore_time"必选。
  --backup_id
    optional    string    body    用于恢复的备份ID。当使用备份文件恢复时需要指定该参数。
  --restore_time
    optional    integer    body    恢复数据的时间点，格式为UNIX时间戳，单位是毫秒，时区为UTC。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB RestoreOldInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB RestoreOldInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_id": "value",
    "restore_time": 1,
    "source_instance_id": "value",
    "target_instance_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB RestoreOldInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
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
