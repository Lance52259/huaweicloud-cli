# ListJobInfoDetail

获取指定实例和时间范围的任务信息（SQL Server）。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/tasklist/detail`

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
  --start_time
    required    string    query    开始时间，格式为UTC时间戳。
  --end_time
    optional    string    query    结束时间，格式为UTC时间戳。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListJobInfoDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListJobInfoDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListJobInfoDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "created": "2020-07-15T08:46:10+0000",
    "ended": "2020-07-15T08:50:29+0000",
    "id": "d161864e-7f64-49ac-81d1-bf91a4eee31b",
    "instance": {
      "id": "dc85f4750ff6422ab8e3d30c638804c8in04",
      "name": "rds-8d43-0003"
    },
    "name": "BackupSnapshotSqlserverInInstance",
    "process": "",
    "status": "Completed",
    "task_detail": {
      "\\\"description\\\":\\\"手动备份实测3rds-8d43-0003\\\"": null,
      "\\\"instanceId\\\":\\\"dc85f4750ff6422ab8e3d30c638804c8in04\\\"": null,
      "\\\"name\\\":\\\"backup-7641\\\"": null
    }
  }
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
