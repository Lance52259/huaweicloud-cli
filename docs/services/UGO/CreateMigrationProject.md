# CreateMigrationProject

创建迁移项目。创建迁移项目需要关联状态为“COMPLETED”的评估项目。迁移项目依次经历以下几个阶段：目标库权限检查、语法转换、验证、下载迁移失败的报告、删除。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/migration-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --evaluation_project_id
    required    integer    body    评估项目ID。
  --migration_project_name
    required    string    body    迁移项目名称。长度为5-50个字符，以英文字母开头，英文字母或数字结束，允许包含下划线和中划线。不允许重复。
  --target_db_info.instance_id
    required    string    body    RDS数据库的实例ID。
  --target_db_info.password
    required    string    body    用户密码。
  --target_db_info.service_name
    required    string    body    service名称。
  --target_db_info.user_name
    required    string    body    用户名。
  --open_gauss_config.permission_check_type
    optional    string    body    权限检查类型。
```

## 请求示例

1. 执行 `hcloud UGO CreateMigrationProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO CreateMigrationProject --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "evaluation_project_id": 1,
    "migration_project_name": "value",
    "open_gauss_config": {
      "permission_check_type": "value"
    },
    "target_db_info": {
      "instance_id": "value",
      "password": "value",
      "service_name": "value",
      "user_name": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud UGO CreateMigrationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
