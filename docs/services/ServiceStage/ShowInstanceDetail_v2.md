# ShowInstanceDetail

此API通过实例ID获取实例详细信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --instance_id
    required    string    path    组件实例ID。
```

## 请求示例

```bash
hcloud ServiceStage ShowInstanceDetail/v2 --cli-profile=profileName --project_id=value --application_id=value --component_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    应用组件实例ID。
  name
    string    应用组件实例名称。
  description
    string    实例描述。
  environment_id
    string    应用组件环境ID。
  platform_type
    string    运行平台类型。
    
    应用可以在不同的平台上运行，可选用的平台的类型有以下几种：cce、vmapp。
  flavor_id
    string    资源规格。
  artifacts.{*}.storage
    string    存储方式，支持swr、obs。
  artifacts.{*}.type
    string    类别，虚机部署为package，容器部署为image。
  artifacts.{*}.url
    string    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  artifacts.{*}.auth
    string    认证方式，支持iam和none，默认为iam。
  artifacts.{*}.version
    string    版本号。
  artifacts.{*}.properties.{*}
    string    属性。
  version
    string    应用组件版本号。
  configuration
    object    应用组件配置，如环境变量。
  creator
    string    创建人。
  create_time
    integer    创建时间。
  update_time
    integer    修改时间。
  external_accesses.[N].id
    string    ID。
  external_accesses.[N].protocol
    string    协议。
  external_accesses.[N].address
    string    访问地址。
  external_accesses.[N].forward_port
    integer    应用组件进程监听端口
  external_accesses.[N].type
    string    类型。
  external_accesses.[N].status
    string    状态。
  external_accesses.[N].create_time
    integer    创建时间。
  external_accesses.[N].update_time
    integer    修改时间。
  refer_resources.[N].id
    string    资源ID。
  refer_resources.[N].type
    string    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
  refer_resources.[N].refer_alias
    string    应用别名，dcs时才提供，支持“distributed_session”、“distributed_cache”、“distributed_session, distributed_cache”，
    
    默认值是“distributed_session, distributed_cache”。
  refer_resources.[N].parameters
    object    引用资源参数。
  status_detail.status
    string    实例状态。
  status_detail.available_replica
    integer    正常实例副本数。
  status_detail.replica
    integer    实例副本数。
  status_detail.fail_detail
    string    失败描述。
    
    cluster_deleted,        // 集群被删除
    
    cluster_unavailable,    // 集群不可用
    
    cluster_inaccessible,   // 集群无法访问
    
    namespace_deleted,      // 命名空间被删除
    
    namespace_unavailable,  // 命名空间不可用
    
    namespace_inaccessible, // 命名空间无法访问
    
    resource_deleted,       // 资源已删除
  status_detail.last_job_id
    string    最近Job ID。
  status_detail.last_job_status
    string    最近Job的状态
  status_detail.enterprise_project_id
    string    企业项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifacts": {
    "container-name": {
      "auth": "iam",
      "storage": "swr",
      "type": "image",
      "url": "100.125.0.198:20202/adminuser/junit-platformstest:1.0"
    }
  },
  "configuration": {},
  "create_time": 0,
  "creator": "string",
  "description": "string",
  "environment_id": "string",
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
  "flavor_id": "MICRO-5G:0.5C:1G",
  "id": "string",
  "name": "string",
  "platform_type": "cce",
  "refer_resources": [
    {
      "id": "b6862a62-d916-11e9-bdf1-0255ac101fd9",
      "parameters": {
        "namespace": "default"
      },
      "refer_alias": null,
      "type": "cce"
    },
    {
      "id": "ecbde1d8-dd03-11e9-8073-fa163e511d78",
      "parameters": {
        "capacity": 10,
        "class": "nfs-rw",
        "name": "cas-e063c731-f304-4c69-908c-a9c656c5d0dc-mbaas-sfs",
        "type": "sfs"
      },
      "refer_alias": null,
      "type": "pvc"
    },
    {
      "id": "b9b8f9ad-1a2e-403d-83f1-cb71a3c06df8",
      "parameters": {
        "subnet": {
          "id": "daac28df-4bb2-435d-af7c-81f0eddc3ab7",
          "name": "subnet-9002"
        }
      },
      "refer_alias": null,
      "type": "vpc"
    }
  ],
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
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
