# BatchUpdateApplicationPermissions

批量修改应用权限。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v3/applications/permissions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_ids.[N]
    required    array<string>    body    应用列表
  --project_id
    required    string    body    项目id
  --roles.[N].can_copy
    required    boolean    body    是否具有复制权限
  --roles.[N].can_create_env
    required    boolean    body    是否具有创建环境权限
  --roles.[N].can_delete
    required    boolean    body    是否具有删除权限
  --roles.[N].can_disable
    required    boolean    body    是否具有禁用权限
  --roles.[N].can_execute
    required    boolean    body    是否具有执行权限
  --roles.[N].can_manage
    required    boolean    body    是否具有权限管理权限
  --roles.[N].can_modify
    required    boolean    body    是否具有编辑权限
  --roles.[N].can_view
    required    boolean    body    是否具有查看权限
  --roles.[N].dev_role_id
    required    string    body    角色id
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "application_ids": [
      {}
    ],
    "project_id": "value",
    "roles": [
      {
        "can_copy": true,
        "can_create_env": true,
        "can_delete": true,
        "can_disable": true,
        "can_execute": true,
        "can_manage": true,
        "can_modify": true,
        "can_view": true,
        "dev_role_id": "value"
      }
    ]
  }
}
```

```bash
hcloud CodeArtsDeploy BatchUpdateApplicationPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
