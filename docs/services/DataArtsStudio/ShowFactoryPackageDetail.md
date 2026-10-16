# ShowFactoryPackageDetail

用于查询指定的发布包详情信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/release-packages/{{package_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID，默认查询default
  --package_id
    required    string    path    发布包ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowFactoryPackageDetail --cli-profile=profileName --project_id=value --package_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  release_package.apply_timestamp
    integer    申请时间，13位时间戳
  release_package.apply_user_id
    string    申请id
  release_package.apply_user_name
    string    申请人名称
  release_package.delete_flag
    integer    是否删除，0:不删除，1:不删除
  release_package.deploy_status
    integer    发布状态，1:待审批,2:成功,3:失败, 5:发布中
  release_package.deploy_timestamp
    integer    发布时间，13位时间戳
  release_package.deploy_user_id
    string    发布人id
  release_package.deploy_user_name
    string    发布人名称
  release_package.package_approvers.[N].user_id
    string    发布包审批人id
  release_package.package_approvers.[N].user_name
    string    发布包审批人id
  release_package.package_id
    string    发布包id
  release_package.package_name
    string    发布包名称
  release_package.project_id
    string    项目ID+workspace+workspaceId
  release_package.workspace_id
    string    工作空间ID
  task_details.[N].deploy_status
    integer    发布状态，1:待审批,2:成功,3:失败, 5:发布中
  task_details.[N].deployed_version
    integer    已发布节点版本
  task_details.[N].item_name
    string    发布任务名称
  task_details.[N].pending_item_id
    string    发布任务ID
  task_details.[N].pending_version
    integer    节点版本
  task_details.[N].script_id
    string    具体脚本ID
  task_details.[N].task_id
    string    作业ID
  task_details.[N].start_job_status
    integer    作业启动状态，2：成功，3：失败
  task_details.[N].submit_timestamp
    integer    提交时间戳，13位时间戳
  task_details.[N].submit_user_id
    string    提交人id
  task_details.[N].submit_user_name
    string    提交人名称
  task_details.[N].task_type
    integer    任务类型（1-作业，2-脚本，3-资源）
  task_details.[N].update_type
    integer    变更类型，默认值1，（1-新增，2-修改，3-删除）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "release_package": "string",
  "task_details": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
