# ListComponentOverviews

通过此API获取应用下所有应用组件部署信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/overviews`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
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

执行 `hcloud ServiceStage ListComponentOverviews/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListComponentOverviews/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_id": "value",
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
hcloud ServiceStage ListComponentOverviews/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    组件个数。
  components.[N].id
    string    组件ID。
  components.[N].application_id
    string    应用ID。
  components.[N].name
    string    应用组件名称。
  components.[N].project_id
    string    项目ID。
  components.[N].runtime
    string    运行时类型。
  components.[N].category
    string    应用组件类型包括：Webapp、MicroService、Common。
  components.[N].sub_category
    string    应用组件子类型。
    
    Webapp的子类型有Web、Magento、Wordpress。
    
    MicroService的子类型有Java Chassis、Go Chassis、Mesher、SpringCloud。
    
    Common的子类型可以为空。
  components.[N].description
    string    组件描述。
  components.[N].status
    integer    取值0或1。
    
    0：表示正常状态。
    
    1：表示正在删除。
  components.[N].source.kind
    string    来源类型。支持源码code和artifact软件包。
  components.[N].source.spec.storage
    string    存储方式，支持软件仓库swr和对象存储obs。
  components.[N].source.spec.type
    string    类别，支持package。
  components.[N].source.spec.url
    string    软件包源码地址，如https://{IP}:20202/xxx/xxx.jar。
  components.[N].source.spec.webUrl
    string    软件包/源码仓库地址
  components.[N].source.spec.auth
    string    认证方式，支持iam，none，默认是iam。
  components.[N].source.spec.properties.endpoint
    string    obs的终端地址，比如：https://obs.region_name.external_domain_name.com。
  components.[N].source.spec.properties.bucket
    string    软件包在obs的桶名。
  components.[N].source.spec.properties.key
    string    obs桶中的对象，一般是软件包名，有文件夹的话要加上文件夹的路径。比如test.jar或者demo/test.jar。
  components.[N].source.spec.repo_type
    string    代码仓类型，支持GitHub、GitLab、Gitee、Bitbucket。
  components.[N].source.spec.repo_url
    string    代码仓url，如：https://github.com/example/demo.git
  components.[N].source.spec.repo_ref
    string    代码分支或者Tag，默认是master。
  components.[N].source.spec.repo_auth
    string    授权名称，在授权列表获取。
  components.[N].build.id
    string    构建ID，查看构建列表获取。
  components.[N].build.parameters.build_cmd
    string    编译命令。默认：
    
    1、根目录存在build.sh：./build.sh
    
    2、根据运行系统，示例如下：
    
    Java和Tomcat：mvn clean package
    
    Nodejs: npm build
  components.[N].build.parameters.dockerfile_path
    string    dockerfile地址。默认是根目录./。
  components.[N].build.parameters.artifact_namespace
    string    构建归档组织，默认cas_{project_id}。
  components.[N].build.parameters.cluster_id
    string    指定构建集群的id。
  components.[N].build.parameters.node_label_selector
    object    key是标签的键，value是标签的值。
  components.[N].creator
    string    创建人。
  components.[N].create_time
    integer    创建时间。
  components.[N].update_time
    integer    修改时间。
  components.[N].instances.[N].instance_id
    string    应用组件实例ID。
  components.[N].instances.[N].instance_name
    string    应用组件实例名称。
  components.[N].instances.[N].description
    string    实例描述。
  components.[N].instances.[N].environment_id
    string    应用组件环境ID。
  components.[N].instances.[N].platform_type
    string    运行平台类型。
    
    应用可以在不同的平台上运行，可选用的平台的类型有以下几种：cce、vmapp。
  components.[N].instances.[N].flavor_id
    string    资源规格。
  components.[N].instances.[N].artifacts.{*}.storage
    string    存储方式，支持swr、obs。
  components.[N].instances.[N].artifacts.{*}.type
    string    类别，虚机部署为package，容器部署为image。
  components.[N].instances.[N].artifacts.{*}.url
    string    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  components.[N].instances.[N].artifacts.{*}.auth
    string    认证方式，支持iam和none，默认为iam。
  components.[N].instances.[N].artifacts.{*}.version
    string    版本号。
  components.[N].instances.[N].artifacts.{*}.properties.{*}
    string    属性。
  components.[N].instances.[N].version
    string    应用组件版本号。
  components.[N].instances.[N].configuration
    object    应用组件配置，如环境变量。
  components.[N].instances.[N].creator
    string    创建人。
  components.[N].instances.[N].create_time
    integer    创建时间。
  components.[N].instances.[N].update_time
    integer    修改时间。
  components.[N].instances.[N].external_accesses.[N].id
    string    ID。
  components.[N].instances.[N].external_accesses.[N].protocol
    string    协议。
  components.[N].instances.[N].external_accesses.[N].address
    string    访问地址。
  components.[N].instances.[N].external_accesses.[N].forward_port
    integer    应用组件进程监听端口
  components.[N].instances.[N].external_accesses.[N].type
    string    类型。
  components.[N].instances.[N].external_accesses.[N].status
    string    状态。
  components.[N].instances.[N].external_accesses.[N].create_time
    integer    创建时间。
  components.[N].instances.[N].external_accesses.[N].update_time
    integer    修改时间。
  components.[N].instances.[N].refer_resources.[N].id
    string    资源ID。
  components.[N].instances.[N].refer_resources.[N].type
    string    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
  components.[N].instances.[N].refer_resources.[N].refer_alias
    string    应用别名，dcs时才提供，支持“distributed_session”、“distributed_cache”、“distributed_session, distributed_cache”，
    
    默认值是“distributed_session, distributed_cache”。
  components.[N].instances.[N].refer_resources.[N].parameters
    object    引用资源参数。
  components.[N].instances.[N].status_detail.status
    string    实例状态。
  components.[N].instances.[N].status_detail.available_replica
    integer    正常实例副本数。
  components.[N].instances.[N].status_detail.replica
    integer    实例副本数。
  components.[N].instances.[N].status_detail.fail_detail
    string    失败描述。
    
    cluster_deleted,        // 集群被删除
    
    cluster_unavailable,    // 集群不可用
    
    cluster_inaccessible,   // 集群无法访问
    
    namespace_deleted,      // 命名空间被删除
    
    namespace_unavailable,  // 命名空间不可用
    
    namespace_inaccessible, // 命名空间无法访问
    
    resource_deleted,       // 资源已删除
  components.[N].instances.[N].status_detail.last_job_id
    string    最近Job ID。
  components.[N].instances.[N].status_detail.last_job_status
    string    最近Job的状态
  components.[N].instances.[N].status_detail.enterprise_project_id
    string    企业项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "components": [
    {
      "application_id": "string",
      "build": {
        "id": "string",
        "parameters": {
          "artifact_namespace": "string",
          "build_cmd": "string",
          "cluster_id": "string",
          "dockerfile_path": "string",
          "node_label_selector": {}
        }
      },
      "category": "Webapp",
      "create_time": 0,
      "creator": "string",
      "description": "string",
      "id": "string",
      "instances": [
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
          "instance_id": "string",
          "instance_name": "string",
          "platform_type": "cce",
          "refer_resources": [
            {
              "id": "string",
              "parameters": {},
              "refer_alias": "string",
              "type": "security_group"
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
      ],
      "name": "string",
      "project_id": "string",
      "runtime": "Tomcat8",
      "source": {
        "kind": "artifact",
        "spec": {
          "auth": "iam",
          "storage": "swr",
          "type": "pacakge",
          "url": "https://100.125.0.198:20202/xxx/xxx.jar"
        }
      },
      "status": 0,
      "sub_category": "Web",
      "update_time": 0
    }
  ],
  "count": 10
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
