# ListInstances

通过此API获取组件下的所有组件实例。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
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

1. 执行 `hcloud ServiceStage ListInstances/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListInstances/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "order_by": "value"
  }
}
```

```bash
hcloud ServiceStage ListInstances/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    实例总数。
  instances
    array    实例列表。
  instances.application_id
    string    应用ID。
  instances.application_name
    string    应用名称。
  instances.artifacts
    string    -
  instances.artifacts.{*}
    object    -
  instances.artifacts.{*}.auth
    string    认证方式，支持iam和none，默认为iam。
  instances.artifacts.{*}.properties
    object    属性。
  instances.artifacts.{*}.properties.{*}
    string    -
  instances.artifacts.{*}.storage
    string    存储方式，支持swr、obs。
  instances.artifacts.{*}.type
    string    类别，虚机部署为package，容器部署为image。
  instances.artifacts.{*}.url
    string    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  instances.artifacts.{*}.version
    string    版本号。
  instances.component_id
    string    组件ID。
  instances.component_name
    string    组件名称。
  instances.create_time
    integer    创建时间。
  instances.creator
    string    创建人。
  instances.environment_id
    string    应用组件环境ID。
  instances.environment_name
    string    环境名称。
  instances.external_accesses
    array    访问方式。
  instances.external_accesses.address
    string    访问地址。
  instances.external_accesses.create_time
    integer    创建时间。
  instances.external_accesses.forward_port
    integer    应用组件进程监听端口
  instances.external_accesses.id
    string    ID。
  instances.external_accesses.protocol
    string    -
  instances.external_accesses.status
    string    -
  instances.external_accesses.type
    string    -
  instances.external_accesses.update_time
    integer    修改时间。
  instances.id
    string    应用组件实例ID。
  instances.name
    string    应用组件实例名称。
  instances.platform_type
    string    运行平台类型。
    应用可以在不同的平台上运行，可选用的平台的类型有以下几种：cce、vmapp。
  instances.status_detail
    string    -
  instances.status_detail.available_replica
    integer    正常实例副本数。
  instances.status_detail.enterprise_project_id
    string    企业项目ID。
  instances.status_detail.fail_detail
    string    -
  instances.status_detail.last_job_id
    string    最近Job ID。
  instances.status_detail.last_job_status
    string    最近Job的状态
  instances.status_detail.replica
    integer    实例副本数。
  instances.status_detail.status
    string    -
  instances.update_time
    integer    修改时间。
  instances.version
    string    应用组件版本号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "instances": [
    {
      "application_id": "string",
      "application_name": "string",
      "artifacts": {
        "container-name": {
          "auth": "iam",
          "storage": "swr",
          "type": "image",
          "url": "100.125.0.198:20202/adminuser/junit-platformstest:1.0"
        }
      },
      "component_id": "string",
      "component_name": "string",
      "create_time": 0,
      "creator": "string",
      "environment_id": "string",
      "environment_name": "string",
      "external_accesses": [
        {
          "address": "string",
          "create_time": 1571626146765,
          "forward_port": 80,
          "id": "xxx",
          "protocol": "HTTP",
          "status": "NORMAL",
          "type": "AUTO_GENERATED",
          "update_time": 1571626146765
        }
      ],
      "id": "string",
      "name": "string",
      "platform_type": "string",
      "status_detail": {
        "available_replica": 1,
        "enterprise_project_id": "0",
        "fail_detail": "cluster_deleted",
        "last_job_id": "xxx",
        "last_job_status": "SUCCEEDED",
        "replica": 1,
        "status": "RUNNING"
      },
      "update_time": 0,
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
