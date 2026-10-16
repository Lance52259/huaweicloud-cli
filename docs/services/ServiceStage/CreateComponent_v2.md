# CreateComponent

应用组件是组成应用的某个业务特性实现，以代码或者软件包为载体，可独立部署运行。

此API用来在应用中创建组件。


- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cas/applications/{{application_id}}/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --category
    required    string    body    应用组件类型包括：Webapp、MicroService、Common。
  --name
    required    string    body    应用组件名称。
  --runtime
    required    string    body    运行时类型。
  --build.parameters.artifact_namespace
    optional    string    body    构建归档组织，默认cas_{project_id}。
  --build.parameters.build_cmd
    optional    string    body    编译命令。默认：
    
    1、根目录存在build.sh：./build.sh
    
    2、根据运行系统，示例如下：
    
    Java和Tomcat：mvn clean package
    
    Nodejs: npm build
  --build.parameters.cluster_id
    optional    string    body    指定构建集群的id。
  --build.parameters.dockerfile_path
    optional    string    body    dockerfile地址。默认是根目录./。
  --build.parameters.node_label_selector
    optional    object    body    指定构建集群的id。
  --description
    optional    string    body    描述。
  --source.kind
    optional    string    body    来源类型。支持源码code和artifact软件包。
  --source.spec.auth
    optional    string    body    认证方式，支持iam，none，默认是iam。
  --source.spec.properties.bucket
    optional    string    body    软件包在obs的桶名。
  --source.spec.properties.endpoint
    optional    string    body    obs的终端地址，比如：https://obs.region_name.external_domain_name.com。
  --source.spec.properties.key
    optional    string    body    obs桶中的对象，一般是软件包名，有文件夹的话要加上文件夹的路径。比如test.jar或者demo/test.jar。
  --source.spec.repo_auth
    optional    string    body    授权名称，在授权列表获取。
  --source.spec.repo_ref
    optional    string    body    代码分支或者Tag，默认是master。
  --source.spec.repo_type
    optional    string    body    代码仓类型，支持GitHub、GitLab、Gitee、Bitbucket。
  --source.spec.repo_url
    optional    string    body    代码仓url，如：https://github.com/example/demo.git
  --source.spec.storage
    optional    string    body    存储方式，支持软件仓库swr和对象存储obs。
  --source.spec.type
    optional    string    body    类别，支持package。
  --source.spec.url
    optional    string    body    软件包源码地址，如https://{IP}:20202/xxx/xxx.jar。
  --source.spec.webUrl
    optional    string    body    软件包/源码仓库地址
  --sub_category
    optional    string    body    应用组件子类型。
    
    Webapp的子类型有Web、Magento、Wordpress。
    
    MicroService的子类型有Java Chassis、Go Chassis、Mesher、SpringCloud。
    
    Common的子类型可以为空。
```

## 请求示例

1. 执行 `hcloud ServiceStage CreateComponent/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateComponent/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "build": {
      "parameters": {
        "artifact_namespace": "value",
        "build_cmd": "value",
        "cluster_id": "value",
        "dockerfile_path": "value",
        "node_label_selector": "value"
      }
    },
    "category": "value",
    "description": "value",
    "name": "value",
    "runtime": "value",
    "source": {
      "kind": "value",
      "spec": {
        "auth": "value",
        "properties": {
          "bucket": "value",
          "endpoint": "value",
          "key": "value"
        },
        "repo_auth": "value",
        "repo_ref": "value",
        "repo_type": "value",
        "repo_url": "value",
        "storage": "value",
        "type": "value",
        "url": "value",
        "webUrl": "value"
      }
    },
    "sub_category": "value"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ServiceStage CreateComponent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  application_id
    string    应用ID。
  build
    string    -
  build.id
    string    构建ID，查看构建列表获取。
  build.parameters
    object    构建任务的环境变量。
  build.parameters.artifact_namespace
    string    构建归档组织，默认cas_{project_id}。
  build.parameters.build_cmd
    string    编译命令。默认：
    
    1、根目录存在build.sh：./build.sh
    
    2、根据运行系统，示例如下：
    
    Java和Tomcat：mvn clean package
    
    Nodejs: npm build
  build.parameters.cluster_id
    string    指定构建集群的id。
  build.parameters.dockerfile_path
    string    dockerfile地址。默认是根目录./。
  build.parameters.node_label_selector
    object    key是标签的键，value是标签的值。
  category
    string    -
  create_time
    integer    创建时间。
  creator
    string    创建者
  description
    string    描述。
  id
    string    应用组件ID。
  name
    string    应用组件名称
  pipeline_ids
    array    流水线Id列表，最多10个。
  project_id
    string    项目ID。
  runtime
    string    -
  source
    string    -
  source.kind
    string    -
  source.spec
    string    -
  source.spec.auth
    string    认证方式，支持iam，none，默认是iam。
  source.spec.properties
    string    -
  source.spec.properties.bucket
    string    软件包在obs的桶名。
  source.spec.properties.endpoint
    string    obs的终端地址，比如：https://obs.region_name.external_domain_name.com。
  source.spec.properties.key
    string    obs桶中的对象，一般是软件包名，有文件夹的话要加上文件夹的路径。比如test.jar或者demo/test.jar。
  source.spec.repo_auth
    string    授权名称，在授权列表获取。
  source.spec.repo_ref
    string    代码分支或者Tag，默认是master。
  source.spec.repo_type
    string    -
  source.spec.repo_url
    string    代码仓url，如：https://github.com/example/demo.git
  source.spec.storage
    string    存储方式，支持软件仓库swr和对象存储obs。
  source.spec.type
    string    类别，支持package。
  source.spec.url
    string    软件包源码地址，如https://{IP}:20202/xxx/xxx.jar。
  source.spec.webUrl
    string    软件包/源码仓库地址
  status
    integer    取值0或1。
    
    0：表示正常状态。
    
    1：表示正在删除。
  sub_category
    string    -
  update_time
    integer    修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "name": "string",
  "pipeline_ids": [
    "string"
  ],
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
