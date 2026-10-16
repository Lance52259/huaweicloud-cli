# ShowSparkJobTemplate

该API用于获取作业模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    -
```

## 请求示例

```bash
hcloud DLI ShowSparkJobTemplate --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  body
    string    模板内容
  body.args
    array    传入主类的参数。
  body.auto_recovery
    boolean    是否开启重试功能，如果开启，可在Spark作业异常失败后自动重试。默认值为“false”。
  body.catalog_name
    string    访问元数据时，需要将该参数配置为dli。
  body.className
    string    批处理作业的Java/Spark主类。
  body.cluster_name
    string    用于指定队列，填写已创建DLI的队列名。
  body.conf
    object    batch配置项。
  body.conf.{*}
    object    -
  body.driverCores
    integer    Spark应用Driver的CPU核数。该配置项会替换sc_type中对应的默认参数。
  body.driverMemory
    string    Spark应用的Driver内存, 参数配置例如2G, 2048M。该配置项会替换“sc_type”中对应的默认参数，使用时必需带单位，否则会启动失败。
  body.executorCores
    integer    Spark应用每个Executor的CPU核数。该配置项会替换sc_type中对应的默认参数。
  body.executorMemory
    string    Spark应用的Executor内存, 参数配置例如2G, 2048M。该配置项会替换“sc_type”中对应的默认参数，使用时必需带单位，否则会启动失败。
  body.feature
    string    作业特性，作业运行在vm队列上支持basic，在container队列上支持basic、ai、custom，其中填写custom时需要同时填写image参数。
  body.file
    string    用户已上传到DLI资源管理系统的类型为jar的资源包名。
  body.files
    array    用户已上传到DLI资源管理系统的类型为file的资源包名。
  body.groups
    array    JSON对象列表，填写用户组类型资源，格式详见请求示例。resources中的name未进行type校验，只要此分组中存在这个名字的包即可。
  body.groups.name
    string    参数解释:   用户组名称 示例: group.tesddws
    约束限制:  无
    取值范围: 无
    默认取值: 无
  body.groups.resources
    array    用户组资源。
  body.groups.resources.name
    string    参数解释:   资源名称 示例: group.tesddws/gsjdbc3.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  body.groups.resources.type
    string    参数解释:   资源类型 示例: jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  body.image
    string    自定义镜像。格式为：组织名/镜像名:镜像版本。当用户设置“feature”为“custom”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用自定义的Spark镜像。关于如何使用自定义镜像，请参考《数据湖探索用户指南》。
  body.jars
    array    用户已上传到DLI资源管理系统的类型为jar的资源包名。
  body.max_retry_times
    integer    最大重试次数。最大值为“100”，默认值为“20”。
  body.modules
    array    依赖的系统资源模块名，具体模块名可通过查询所有资源包接口查看。
    DLI系统提供了用于执行跨源作业的依赖模块，各个不同的服务对应的模块列表如下：
    CloudTable/MRS HBase: sys.datasource.hbase
    CloudTable/MRS OpenTSDB: sys.datasource.opentsdb
    RDS MySQL: sys.datasource.rds
    RDS PostGre: 不需要选
    DWS: 不需要选
    CSS: sys.datasource.css
  body.name
    string    创建时用户指定的批处理名称，不能超过128个字符。
  body.numExecutors
    integer    Spark应用Executor的个数。该配置项会替换sc_type中对应的默认参数。
  body.obs_bucket
    string    保存Spark作业的obs桶，需要保存作业时配置该参数
  body.pyFiles
    array    用户已上传到DLI资源管理系统的类型为pyFile的资源包名。
  body.queue
    string    用于指定队列，填写已创建DLI的队列名
  body.resources
    array    JSON对象列表，填写用户已上传到队列的类型为JSON的资源包名和类型。
  body.resources.name
    string    参数解释:   资源名称 示例: group.tesddws/gsjdbc3.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  body.resources.type
    string    参数解释:   资源类型 示例: jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  body.sc_type
    string    计算资源类型，目前可接受参数A, B, C。如果不指定，则按最小类型创建。
    资源类型：
    A：物理资源：8核32G内存，driverCores：2；executorCores：1；driverMemory：7G；executorMemory：4G；numExecutor：6。
    B：16核64G内存,2,2,7G,8G,7。
    C：32核128G内存,4,2,15G,8G,14。
  body.spark_version
    string    作业使用spark组件的版本号，在feature为“basic”或“ai”时填写，若不填写，则使用默认的spark组件版本号2.3.2。
  description
    string    模板描述
  group
    string    组名
  id
    string    模板id
  language
    string    语言
  name
    string    模板名字
  owner
    string    模板拥有者
  type
    string    模板类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "args": [
      "string"
    ],
    "auto_recovery": true,
    "catalog_name": "string",
    "className": "org.apache.spark.examples.SparkPi",
    "cluster_name": "test",
    "conf": {
      "{*}": {}
    },
    "driverCores": 8,
    "driverMemory": "2G",
    "executorCores": 8,
    "executorMemory": "2G",
    "feature": "basic",
    "file": "batchTest/spark-examples_2.11-2.1.0.luxor.jar",
    "files": "[\"count.txt\"]",
    "groups": [
      {
        "name": "group.tesddws",
        "resources": [
          {
            "name": "group.tesddws/gsjdbc3.jar",
            "type": "jar"
          }
        ]
      }
    ],
    "image": "string",
    "jars": [
      "string"
    ],
    "max_retry_times": 0,
    "modules": [
      "string"
    ],
    "name": "TestDemo4",
    "numExecutors": 6,
    "obs_bucket": "string",
    "pyFiles": [
      "string"
    ],
    "queue": "string",
    "resources": [
      {
        "name": "group.tesddws/gsjdbc3.jar",
        "type": "jar"
      }
    ],
    "sc_type": "A",
    "spark_version": "string"
  },
  "description": "string",
  "group": "string",
  "id": "string",
  "language": "string",
  "name": "string",
  "owner": "string",
  "type": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
