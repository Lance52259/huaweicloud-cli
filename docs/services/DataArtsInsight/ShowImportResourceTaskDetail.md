# ShowImportResourceTaskDetail

获取导入任务详情

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resource-package/import-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --task_id
    required    string    path    导入任务ID
```

## 请求示例

```bash
hcloud DataArtsInsight ShowImportResourceTaskDetail --cli-profile=profileName --project_id=value --X-Workspace-Id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    id
  domain_id
    string    domain id
  workspace_id
    string    工作空间id
  workspace_name
    string    工作空间名称
  import_param.package_name
    string    导入文件名称
  import_param.target_workspce_id
    string    导入目标工作空间ID
  import_param.target_workspce_name
    string    导入目标工作空间名称
  import_param.origin_workspace_id
    string    跨空间导入模式-源工作空间ID
  import_param.origin_workspace_name
    string    跨空间导入模式-源工作空间名称
  import_param.access_code
    string    提取码
  import_param.export_strategy
    string    导入策略  replace|addNew
  import_param.rule_id
    string    跨空间一键导入模式下的导出规则ID
  import_param.with_permission
    boolean    是否携带协同权限
  obs_bucket
    string    obs桶名称
  obs_object
    string    obs对象路径
  import_detail
    string    导入明细
  status
    integer    结果状态：-1:未激活 0：待处理 1：成功；2：失败；3：部分成功 4：处理中
  import_type
    string    import：资源包导入；crossSpaceImport：跨空间一键导入
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_date": 1222212121,
  "create_user": "张三",
  "create_user_name": "张三",
  "domain_id": "ad9e2f08-16ea-4036-87eb-1f9619b6c313",
  "id": "2406a337-000d-4fac-a5b2-b01a61d2043b",
  "import_detail": "导入成功【 导出资源清单 】 数据源: 1 ;【 导入参数清单 】: 目标工作空间: 示例工作空间 ; 是否替换: false ;是否携带权限信息：false",
  "import_param": {
    "access_code": "AJc8I2",
    "export_strategy": "replace|addNew",
    "origin_workspace_id": "1233c92-dd4c-4721-b8fd-a72af3945b61",
    "origin_workspace_name": "示例工作空间2",
    "package_name": "未命名资源包",
    "rule_id": "2406a337-000d-4fac-a5b2-b01a61d2043b",
    "target_workspce_id": "b8913c92-dd4c-4721-b8fd-a72af3945b61",
    "target_workspce_name": "示例工作空间",
    "with_permission": false
  },
  "import_type": "import|crossSpaceImport",
  "obs_bucket": "test",
  "obs_object": "test.zip",
  "status": 1,
  "update_date": 1222212121,
  "workspace_id": "12913c92-dd4c-4721-b8fd-a72af3945b61",
  "workspace_name": "示例工作空间"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
