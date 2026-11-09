# CreateSparkJob

该API用于在某个队列上创建作业。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/batches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --USER-ID
    optional    string    header    参数解释:   用户ID 示例: 48cc2c48765f481480c7db940d6409d1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --className
    required    string    body    参数解释:   批处理作业的Java/Spark主类 示例: org.apache.spark.examples.SparkPi
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --file
    required    string    body    参数解释:   用户已上传到DLI资源管理系统的类型为jar的资源包名 示例: batchTest/spark-examples_2.11-2.1.0.luxor.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --args.[N]
    optional    array<string>    body    参数解释:   传入主类的参数 示例: -o result.txt
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --auto_recovery
    optional    boolean    body    参数解释:   是否开启重试功能，如果开启，可在Spark作业异常失败后自动重试 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  --catalog_name
    optional    string    body    访问元数据时，需要将该参数配置为dli。
  --cluster_name
    optional    string    body    参数解释:   用于指定队列，填写已创建DLI的队列名 示例: test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --conf.{*}
    optional    object    body    参数解释:   batch配置项
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --driverCores
    optional    integer    body    参数解释:   Spark应用Driver的CPU核数。该配置项会替换sc_type中对应的默认参数 示例: 8
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --driverMemory
    optional    string    body    参数解释:   Spark应用的Driver内存, 参数配置例如2G,2048M。该配置项会替换“sc_type”中对应的默认参数，使用时必需带单位，否则会启动失败 示例: 2G
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --execution_agency_urn
    optional    string    body    参数解释:   授权给DLI的委托名。Spark3.3.1版本时支持配置该参数。 示例: agency
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --executorCores
    optional    integer    body    参数解释:   Spark应用每个Executor的CPU核数。该配置项会替换sc_type中对应的默认参数 示例: 8
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --executorMemory
    optional    string    body    参数解释:   Spark应用的Executor内存, 参数配置例如2G,2048M。该配置项会替换“sc_type”中对应的默认参数，使用时必需带单位，否则会启动失败。 示例: 2G
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --feature
    optional    string    body    参数解释:   作业特性，作业运行在vm队列上支持basic，在container队列上支持basic、ai、custom，其中填写custom时需要同时填写image参数 示例: basic
    约束限制:  无
    取值范围: basic（基础型） ai（AI增强型） custom（自定义型）
    默认取值: 无
  --files.[N]
    optional    array<string>    body    参数解释:   用户已上传到DLI资源管理系统的类型为file的资源包名 示例: ["count.txt"]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --groups.[N].name
    optional    string    body    参数解释:   用户组名称 示例: group.tesddws
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --groups.[N].resources.[N].name
    optional    string    body    参数解释:   资源名称 示例: group.tesddws/gsjdbc3.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --groups.[N].resources.[N].type
    optional    string    body    参数解释:   资源类型 示例: jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --image
    optional    string    body    参数解释:   自定义镜像。格式为：组织名/镜像名:镜像版本。当用户设置“feature”为“custom”时，该参数生效。用户可通过与“feature”参数配合使用，指定作业运行使用自定义的Spark镜像。关于如何使用自定义镜像，请参考《数据湖探索用户指南》 示例: ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow 
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --jars.[N]
    optional    array<string>    body    参数解释:   用户已上传到DLI资源管理系统的类型为jar的程序包名。也支持指定OBS路径，例如：obs://桶名/包名 示例: obs://cwk/jars/com/example/demo
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --max_retry_times
    optional    integer    body    参数解释:   最大重试次数 示例: 100
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: false
  --modules.[N]
    optional    array<string>    body    参数解释:   依赖的系统资源模块名，具体模块名可通过查询所有资源包接口查看。 DLI系统提供了用于执行跨源作业的依赖模块，各个不同的服务对应的模块列表如下： CloudTable/MRS HBase: sys.datasource.hbase CloudTable/MRS OpenTSDB: sys.datasource.opentsdb RDS MySQL: sys.datasource.rds RDS PostGre: 不需要选 DWS: 不需要选 CSS: sys.datasource.css 示例: ["sys.datasource.hbase","sys.datasource.rds"]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --name
    optional    string    body    参数解释:   创建时用户指定的批处理名称 示例: TestDemo4
    约束限制:  不超过128个字符的字符串
    取值范围: 无
    默认取值: 无
  --numExecutors
    optional    integer    body    参数解释:   Spark应用Executor的个数。该配置项会替换sc_type中对应的默认参数 示例: 6
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --obs_bucket
    optional    string    body    参数解释:   保存Spark作业的obs桶，需要保存作业时配置该参数 示例: rain3
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --pyFiles.[N]
    optional    array<string>    body    参数解释:   用户已上传到DLI资源管理系统的类型为pyFile的资源包名。也支持指定OBS路径，例如：obs://桶名/包名 示例: obs://cwk/py/com/example/demo
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --queue
    optional    string    body    参数解释:   用于指定队列，填写已创建DLI的队列名 示例: gen_native
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --resources.[N].name
    optional    string    body    参数解释:   资源名称 示例: group.tesddws/gsjdbc3.jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --resources.[N].type
    optional    string    body    参数解释:   资源类型 示例: jar
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --sc_type
    optional    string    body    参数解释:   计算资源类型，目前可接受参数A, B, C。如果不指定，则按最小类型创建。 示例: A
    约束限制:  无
    取值范围: A：物理资源：8核32G内存，driverCores：2；executorCores：1；driverMemory：7G；executorMemory：4G；numExecutor：6。 B：16核64G内存,2,2,7G,8G,7。 C：32核128G内存,4,2,15G,8G,14。
    默认取值: 无
  --spark_version
    optional    string    body    参数解释:   作业使用spark组件的版本号，在feature为“basic”或“ai”时填写，若不填写，则使用默认的spark组件版本号2.3.2 示例: 2.3.2
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateSparkJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateSparkJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "args": [
      {}
    ],
    "auto_recovery": false,
    "catalog_name": "dli",
    "className": "org.apache.spark.examples.SparkPi",
    "cluster_name": "test",
    "conf": {
      "{*}": "value"
    },
    "driverCores": 8,
    "driverMemory": "2G",
    "execution_agency_urn": "agency",
    "executorCores": 8,
    "executorMemory": "2G",
    "feature": "basic",
    "file": "batchTest/spark-examples_2.11-2.1.0.luxor.jar",
    "files": [
      {}
    ],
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
    "image": "ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow",
    "jars": [
      {}
    ],
    "max_retry_times": 100,
    "modules": [
      {}
    ],
    "name": "TestDemo4",
    "numExecutors": 6,
    "obs_bucket": "rain3",
    "pyFiles": [
      {}
    ],
    "queue": "gen_native",
    "resources": [
      {
        "name": "group.tesddws/gsjdbc3.jar",
        "type": "jar"
      }
    ],
    "sc_type": "A",
    "spark_version": "2.3.2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateSparkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  appId
    string    参数解释:   批处理作业的后台app id 示例: batch-session-ca2a4042-0db9-45ab-bc7f-ae6a56846348:30671
    约束限制:  无
    取值范围: 无
    默认取值: 无
  cluster_name
    string    参数解释:   会话所在队列
    约束限制:  无
    取值范围: 无
    默认取值: 无
  create_time
    integer    参数解释:   Batch的创建时间。是单位为“毫秒”的时间戳
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  duration
    integer    参数解释:  作业运行时长，单位毫秒 示例: 213038
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  id
    string    参数解释:   Batch作业的id 示例: 80ceaaff-3cfc-4162-a56f-70031ea4fa91
    约束限制:  无
    取值范围: 无
    默认取值: 无
  image
    string    参数解释:  自定义镜像。格式为：组织名/镜像名:镜像版本 示例: ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow
    约束限制:  无
    取值范围: 无
    默认取值: 无
  kind
    string    参数解释:  批处理作业类型，只支持spark类型参数 示例: spark
    约束限制:  无
    取值范围: spark
    默认取值: 无
  log.[N]
    array<string>    参数解释:   显示当前Batch作业的最后10条记录
    约束限制:  无
    取值范围: 无
    默认取值: 无
  name
    string    参数解释:   创建时用户指定的批处理名称，不能超过128个字符 示例: test_spark
    约束限制:  不超过128个字符的字符串
    取值范围: 无
    默认取值: 无
  owner
    string    参数解释:   批处理作业所属用户 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
  proxyUser
    string    参数解释:  批处理作业所属代理用户（资源租户） 示例: tenant1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queue
    string    参数解释:  用于指定队列，填写已创建DLI的队列名 示例: gen0218
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sc_type
    string    参数解释: 计算资源类型，目前可接受参数A, B, C。如果不指定，则按最小类型创建。 示例: A
    约束限制: 无
    取值范围: A：物理资源：8核32G内存，driverCores：2；executorCores：1；driverMemory：7G；executorMemory：4G；numExecutor：6 B：16核64G内存,2,2,7G,8G,7 C：32核128G内存,4,2,15G,8G,14
    默认取值: 无
  state
    string    参数解释:   Batch作业的状态 示例: starting
    约束限制:  无
    取值范围: starting：正在启动 running：正在执行任务 dead：session已退出 success：session停止成功 recovering：正在恢复
    默认取值: 无
  update_time
    integer    参数解释:  批处理作业的更新时间。是单位为“毫秒”的时间戳 示例: 1739867779341
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "appId": "batch-session-ca2a4042-0db9-45ab-bc7f-ae6a56846348:30671",
  "cluster_name": "test",
  "create_time": 1739864574559,
  "duration": 213038,
  "id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "image": "ceshi/spark_general-x86_64:3.3.1-2.3.7.1720240718867424736954752.tensorflow",
  "kind": "spark",
  "log": [
    "string"
  ],
  "name": "test_spark",
  "owner": "ei_dlics_d00352431",
  "proxyUser": "tenant1",
  "queue": "gen0218",
  "sc_type": "A",
  "state": " starting",
  "update_time": 1739867779341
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
