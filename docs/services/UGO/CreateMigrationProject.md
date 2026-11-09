# CreateMigrationProject

创建迁移项目。创建迁移项目需要关联状态为“COMPLETED”的评估项目。迁移项目依次经历以下几个阶段：目标库权限检查、语法转换、验证、下载迁移失败的报告、删除。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/migration-projects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud UGO CreateMigrationProject --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UGO CreateMigrationProject --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "evaluation_project_id": 1,
    "migration_project_name": "",
    "open_gauss_config": {
      "permission_check_type": "objectowner"
    },
    "target_db_info": {
      "instance_id": "a64228b3f0564116870e9b01b746b302in07",
      "password": "Ugo@123#",
      "service_name": "ugo",
      "user_name": "root"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud UGO CreateMigrationProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
