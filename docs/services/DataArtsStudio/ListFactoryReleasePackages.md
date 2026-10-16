# ListFactoryReleasePackages

用于查询发布包的列表信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/factory/release-packages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID，默认查询default空间
  --apply_begin_time
    optional    integer    body    申请开始时间，13位时间戳
  --apply_end_time
    optional    integer    body    申请结束时间，13位时间戳
  --apply_user_name
    optional    string    body    申请人名称
  --apply_user_name_filter.[N]
    optional    array<string>    body    申请人名称集合，根据该字段筛选，如果选择了apply_user_name，则该名称必须包含在集合内
  --deploy_begin_time
    optional    integer    body    发布开始时间，13位时间戳
  --deploy_end_time
    optional    integer    body    发布结束时间，13位时间戳
  --deploy_status_filter.[N]
    optional    array<integer>    body    发布状态集合: 1:待审批,2:成功,3:失败, 5:发布中
  --deploy_user_name
    optional    string    body    发布人名称
  --deploy_user_name_filter.[N]
    optional    array<string>    body    发布人名称集合，根据该字段筛选，如果选择了apply_user_name，则该名称必须包含在集合内
  --key_word
    optional    string    body    包名package_name关键字
  --limit
    optional    integer    body    分页返回结果，默认是10
  --offset
    optional    integer    body    分页的起始页，默认值位0，取值范围大于等于0
  --order_column
    optional    string    body    排序字段，默认是apply_timestamp
  --sorted_direction
    optional    string    body    排序方向，默认是desc
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryReleasePackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryReleasePackages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apply_begin_time": 1,
    "apply_end_time": 1,
    "apply_user_name": "value",
    "apply_user_name_filter": [
      {}
    ],
    "deploy_begin_time": 1,
    "deploy_end_time": 1,
    "deploy_status_filter": [
      {}
    ],
    "deploy_user_name": "value",
    "deploy_user_name_filter": [
      {}
    ],
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "order_column": "value",
    "sorted_direction": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryReleasePackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].apply_timestamp
    integer    申请时间，13位时间戳
  data.[N].apply_user_id
    string    申请人id
  data.[N].apply_user_name
    string    申请人名称
  data.[N].delete_flag
    integer    是否删除，0:没有删除，1:删除
  data.[N].deploy_status
    integer    发布状态，1:待审批,2:成功,3:失败, 5:发布中
  data.[N].deploy_timestamp
    integer    发布时间，13位时间戳
  data.[N].deploy_user_id
    string    发布人id
  data.[N].deploy_user_name
    string    发布人名称
  data.[N].package_approvers.[N].user_id
    string    发布包审批人id
  data.[N].package_approvers.[N].user_name
    string    发布包审批人名称
  data.[N].package_id
    string    发布包id
  data.[N].package_name
    string    发布包名称
  data.[N].project_id
    string    项目ID和空间信息，以 项目ID-workspace-空间ID 拼接。
  data.[N].workspace_id
    string    发布包所在空间ID
  total
    integer    发布包个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "string"
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
