# ConfirmTargetDbType

评估项目确认目标数据库类型。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/evaluation-projects/target-confirmation`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evaluation_project_id
    required    string    body    评估项目ID。
  --target_db_type
    required    string    body    目标数据库类型。
  --target_db_version
    required    string    body    目标数据库版本。
```

## 请求示例

```bash
hcloud UGO ConfirmTargetDbType --cli-profile=profileName --project_id=value --evaluation_project_id=value --target_db_type=value --target_db_version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  evaluation_project_id
    integer    评估项目ID。
  evaluation_project_name
    string    评估项目名称。
  evaluation_project_status
    string    评估项目状态。
  project_status_detail.object_collection_status
    string    采集的状态。
  project_status_detail.object_collection_progress
    string    采集的进度。
  project_status_detail.pre_migration_status
    string    评估的状态。
  project_status_detail.pre_migration_progress
    string    评估的进度。
  source_db_type
    string    源数据库类型。
  source_db_version
    string    源数据库版本。
  target_db_type
    string    目标数据库类型。
  target_db_version
    string    目标数据库版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "evaluation_project_id": "230",
  "evaluation_project_name": "best_UGO",
  "evaluation_project_status": "PENDING",
  "project_status_detail": {
    "object_collection_status": "COMPLETED",
    "pre_migration_status": "COMPLETED"
  },
  "source_db_type": "ORACLE",
  "target_db_type": "RDS for MySQL",
  "target_db_version": "5.7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
