# ShowMigrationTaskStats

查询在线迁移进度明细。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/migration-task/{{task_id}}/stats`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DCS ShowMigrationTaskStats --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  full_migration_progress
    string    全量迁移进度百分比。
  offset
    string    增量迁移偏移量。
  source_dbsize
    string    源redis键数量
  target_dbsize
    string    目标redis键数量
  target_input_kbps
    string    目标redis键写入流量，单位KB/s
  target_ops
    string    目标redis每秒并发操作数
  is_migrating
    boolean    迁移任务是否在进行
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_migration_progress": 100,
  "is_migrating": true,
  "offset": 100,
  "source_dbsize": 531221,
  "target_dbsize": 531211,
  "target_input_kbps": 50,
  "target_ops": 5300
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4133",
  "error_msg": "Instance job is not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
