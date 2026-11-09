# ListInstances

通过此API获取组件下的所有组件实例。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances`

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

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ListInstances/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListInstances/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ListInstances/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    实例总数。
  instances.[N].id
    string    应用组件实例ID。
  instances.[N].application_id
    string    应用ID。
  instances.[N].application_name
    string    应用名称。
  instances.[N].component_id
    string    组件ID。
  instances.[N].component_name
    string    组件名称。
  instances.[N].name
    string    应用组件实例名称。
  instances.[N].environment_id
    string    应用组件环境ID。
  instances.[N].environment_name
    string    环境名称。
  instances.[N].platform_type
    string    运行平台类型。
    应用可以在不同的平台上运行，可选用的平台的类型有以下几种：cce、vmapp。
  instances.[N].version
    string    应用组件版本号。
  instances.[N].external_accesses.[N].id
    string    ID。
  instances.[N].external_accesses.[N].protocol
    string    协议。
  instances.[N].external_accesses.[N].address
    string    访问地址。
  instances.[N].external_accesses.[N].forward_port
    integer    应用组件进程监听端口
  instances.[N].external_accesses.[N].type
    string    类型。
  instances.[N].external_accesses.[N].status
    string    状态。
  instances.[N].external_accesses.[N].create_time
    integer    创建时间。
  instances.[N].external_accesses.[N].update_time
    integer    修改时间。
  instances.[N].artifacts.{*}.storage
    string    存储方式，支持swr、obs。
  instances.[N].artifacts.{*}.type
    string    类别，虚机部署为package，容器部署为image。
  instances.[N].artifacts.{*}.url
    string    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  instances.[N].artifacts.{*}.auth
    string    认证方式，支持iam和none，默认为iam。
  instances.[N].artifacts.{*}.version
    string    版本号。
  instances.[N].artifacts.{*}.properties.{*}
    string    属性。
  instances.[N].creator
    string    创建人。
  instances.[N].create_time
    integer    创建时间。
  instances.[N].update_time
    integer    修改时间。
  instances.[N].status_detail.status
    string    实例状态。
  instances.[N].status_detail.available_replica
    integer    正常实例副本数。
  instances.[N].status_detail.replica
    integer    实例副本数。
  instances.[N].status_detail.fail_detail
    string    失败描述。
    
    cluster_deleted,        // 集群被删除
    
    cluster_unavailable,    // 集群不可用
    
    cluster_inaccessible,   // 集群无法访问
    
    namespace_deleted,      // 命名空间被删除
    
    namespace_unavailable,  // 命名空间不可用
    
    namespace_inaccessible, // 命名空间无法访问
    
    resource_deleted,       // 资源已删除
  instances.[N].status_detail.last_job_id
    string    最近Job ID。
  instances.[N].status_detail.last_job_status
    string    最近Job的状态
  instances.[N].status_detail.enterprise_project_id
    string    企业项目ID。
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
