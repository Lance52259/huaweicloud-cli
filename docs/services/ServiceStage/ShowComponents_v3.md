# ShowComponents

此API用来获取所有组件

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_name
    optional    string    query    应用名称
  --component_name
    optional    string    query    组件名称
  --limit
    optional    integer    query    指定个数，明确指定的时候用于分页，取值[0, 100]。不指定的时候表示不分页，最多查询1000条记录。
  --offset
    optional    integer    query    指定查询偏移量，默认偏移量为0.
  --order
    optional    string    query    desc/asc，默认desc。
  --order_by
    optional    string    query    排序字段，默认按创建时间排序。
    
    排序字段支持枚举值：create_time、name、update_time。
```

## 请求示例

1. 执行 `hcloud ServiceStage ShowComponents/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ShowComponents/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_name": "value",
    "component_name": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ShowComponents/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  components
    array    -
  components.application_id
    string    -
  components.application_name
    string    -
  components.creator
    string    -
  components.environment_id
    string    -
  components.environment_name
    string    -
  components.external_accesses
    array    -
  components.external_accesses.address
    string    -
  components.external_accesses.forward_port
    integer    -
  components.external_accesses.protocol
    string    -
  components.id
    string    -
  components.labels
    array    -
  components.labels.key
    string    -
  components.labels.value
    string    -
  components.name
    string    -
  components.platform_type
    string    -
  components.runtime_stack
    string    -
  components.runtime_stack.deploy_mode
    string    -
  components.runtime_stack.name
    string    -
  components.runtime_stack.type
    string    -
  components.runtime_stack.version
    string    -
  components.source
    string    -
  components.source.auth
    string    -
  components.source.kind
    string    -
  components.source.repo_auth
    string    -
  components.source.repo_namespace
    string    -
  components.source.repo_ref
    string    -
  components.source.repo_type
    string    -
  components.source.repo_url
    string    -
  components.source.storage
    string    -
  components.source.url
    string    -
  components.source.version
    string    软件包版本
  components.source.web_url
    string    -
  components.status
    string    -
  components.status.artifact
    string    -
  components.status.artifact.type
    string    虚机类型的均为package，其他一律为iamge
  components.status.artifact.url
    string    软件包/镜像地址。
  components.status.available_replica
    integer    -
  components.status.component_status
    string    -
  components.status.create_time
    integer    创建时间。
  components.status.creator
    string    -
  components.status.fail_detail
    string    -
  components.status.last_job_id
    string    -
  components.status.replica
    integer    -
  components.status.update_time
    integer    修改时间。
  components.version
    string    -
  count
    integer    组件数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "components": [
    {
      "application_id": "string",
      "application_name": "string",
      "creator": "string",
      "environment_id": "string",
      "environment_name": "string",
      "id": "string",
      "labels": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "name": "string",
      "runtime_stack": {
        "deploy_mode": "container",
        "name": "string",
        "type": "string",
        "version": "string"
      },
      "source": {
        "auth": "string",
        "kind": "code",
        "repo_auth": "string",
        "repo_namespace": "string",
        "repo_ref": "string",
        "repo_type": "string",
        "repo_url": "string",
        "storage": "obs",
        "url": "string",
        "version": "string",
        "web_url": "string"
      },
      "status": {
        "available_replica": 1,
        "component_status": "RUNNING",
        "create_time": 12334324534,
        "creator": "user",
        "fail_detail": "cluster_deleted",
        "last_job_id": "xxx",
        "replica": 1,
        "update_time": 22335345345
      },
      "version": "string"
    }
  ],
  "count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
