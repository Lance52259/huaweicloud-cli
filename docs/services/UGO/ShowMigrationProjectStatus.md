# ShowMigrationProjectStatus

查询迁移项目状态。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_project_id
    required    string    path    迁移项目ID。
```

## 请求示例

```bash
hcloud UGO ShowMigrationProjectStatus --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  migration_project_id
    integer    迁移项目ID。
  migration_project_name
    string    迁移项目名称。
  evaluation_project_id
    integer    评估项目ID。
  evaluation_project_name
    string    评估项目名称。
  migration_project_status
    string    迁移项目状态。
  permission_check_status
    string    目标库权限检查状态。
  resource_id
    string    资源ID。
  created_time
    string    创建时间。
  updated_time
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_time": "2022-06-20T06:38:52Z",
  "evaluation_project_id": 191,
  "evaluation_project_name": "OPEN_API_EVALUATION",
  "migration_project_id": 243,
  "migration_project_name": "OPEN_API_MIGRATION",
  "migration_project_status": "READY",
  "permission_check_status": "SUCCESS",
  "resource_id": "28c045f5-7941-4a2c-85d2-8587334bcacc",
  "updated_time": "2022-06-20T06:38:52Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
