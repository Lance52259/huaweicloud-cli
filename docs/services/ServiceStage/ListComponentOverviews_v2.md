# ListComponentOverviews

通过此API获取应用下所有应用组件部署信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/applications/{{application_id}}/components/overviews`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ServiceStage ListComponentOverviews/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ListComponentOverviews/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ServiceStage ListComponentOverviews/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  components
    array    组件部署信息列表。
  components.application_id
    string    应用ID。
  components.build
    string    -
  components.build.id
    string    构建ID，查看构建列表获取。
  components.build.parameters
    object    构建任务的环境变量。
  components.build.parameters.artifact_namespace
    string    构建归档组织，默认cas_{project_id}。
  components.build.parameters.build_cmd
    string    编译命令。默认：
    
    1、根目录存在build.sh：./build.sh
    
    2、根据运行系统，示例如下：
    
    Java和Tomcat：mvn clean package
    
    Nodejs: npm build
  components.build.parameters.cluster_id
    string    指定构建集群的id。
  components.build.parameters.dockerfile_path
    string    dockerfile地址。默认是根目录./。
  components.build.parameters.node_label_selector
    object    key是标签的键，value是标签的值。
  components.category
    string    -
  components.create_time
    integer    创建时间。
  components.creator
    string    创建人。
  components.description
    string    组件描述。
  components.id
    string    组件ID。
  components.instances
    array    组件部署信息列表。
  components.instances.artifacts
    string    -
  components.instances.artifacts.{*}
    object    -
  components.instances.artifacts.{*}.auth
    string    认证方式，支持iam和none，默认为iam。
  components.instances.artifacts.{*}.properties
    object    属性。
  components.instances.artifacts.{*}.properties.{*}
    string    -
  components.instances.artifacts.{*}.storage
    string    存储方式，支持swr、obs。
  components.instances.artifacts.{*}.type
    string    类别，虚机部署为package，容器部署为image。
  components.instances.artifacts.{*}.url
    string    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  components.instances.artifacts.{*}.version
    string    版本号。
  components.instances.configuration
    object    应用组件配置，如环境变量。
  components.instances.create_time
    integer    创建时间。
  components.instances.creator
    string    创建人。
  components.instances.description
    string    实例描述。
  components.instances.environment_id
    string    应用组件环境ID。
  components.instances.external_accesses
    array    访问方式列表。
  components.instances.external_accesses.address
    string    访问地址。
  components.instances.external_accesses.create_time
    integer    创建时间。
  components.instances.external_accesses.forward_port
    integer    应用组件进程监听端口
  components.instances.external_accesses.id
    string    ID。
  components.instances.external_accesses.protocol
    string    -
  components.instances.external_accesses.status
    string    -
  components.instances.external_accesses.type
    string    -
  components.instances.external_accesses.update_time
    integer    修改时间。
  components.instances.flavor_id
    string    -
  components.instances.instance_id
    string    应用组件实例ID。
  components.instances.instance_name
    string    应用组件实例名称。
  components.instances.platform_type
    string    -
  components.instances.refer_resources
    array    部署资源列表。
  components.instances.refer_resources.id
    string    资源ID。
  components.instances.refer_resources.parameters
    object    引用资源参数。
  components.instances.refer_resources.refer_alias
    string    -
  components.instances.refer_resources.type
    string    -
  components.instances.status_detail
    string    -
  components.instances.status_detail.available_replica
    integer    正常实例副本数。
  components.instances.status_detail.enterprise_project_id
    string    企业项目ID。
  components.instances.status_detail.fail_detail
    string    -
  components.instances.status_detail.last_job_id
    string    最近Job ID。
  components.instances.status_detail.last_job_status
    string    最近Job的状态
  components.instances.status_detail.replica
    integer    实例副本数。
  components.instances.status_detail.status
    string    -
  components.instances.update_time
    integer    修改时间。
  components.instances.version
    string    应用组件版本号。
  components.name
    string    应用组件名称。
  components.project_id
    string    项目ID。
  components.runtime
    string    -
  components.source
    string    -
  components.source.kind
    string    -
  components.source.spec
    string    -
  components.source.spec.auth
    string    认证方式，支持iam，none，默认是iam。
  components.source.spec.properties
    string    -
  components.source.spec.properties.bucket
    string    软件包在obs的桶名。
  components.source.spec.properties.endpoint
    string    obs的终端地址，比如：https://obs.region_name.external_domain_name.com。
  components.source.spec.properties.key
    string    obs桶中的对象，一般是软件包名，有文件夹的话要加上文件夹的路径。比如test.jar或者demo/test.jar。
  components.source.spec.repo_auth
    string    授权名称，在授权列表获取。
  components.source.spec.repo_ref
    string    代码分支或者Tag，默认是master。
  components.source.spec.repo_type
    string    -
  components.source.spec.repo_url
    string    代码仓url，如：https://github.com/example/demo.git
  components.source.spec.storage
    string    存储方式，支持软件仓库swr和对象存储obs。
  components.source.spec.type
    string    类别，支持package。
  components.source.spec.url
    string    软件包源码地址，如https://{IP}:20202/xxx/xxx.jar。
  components.source.spec.webUrl
    string    软件包/源码仓库地址
  components.status
    integer    取值0或1。
    
    0：表示正常状态。
    
    1：表示正在删除。
  components.sub_category
    string    -
  components.update_time
    integer    修改时间。
  count
    integer    组件个数。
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
