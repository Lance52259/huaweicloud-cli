# ShowSparkJob

该API用于根据批处理作业的id查询作业详情。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/batches/{{batch_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --batch_id
    required    string    path    参数解释:  批处理作业的ID 示例: 0a324461-d9d9-45da-a52a-3b3c7a3d809e
    约束限制:  无
    取值范围: 无
    默认取值: 无
```

## 请求示例

```bash
hcloud DLI ShowSparkJob --cli-profile=profileName --project_id=value --batch_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  appId
    string    参数解释:  批处理作业的后台app id 示例: batch-session-83ce2d53-8ae4-4afa-a0e2-e71a7aaa015c:30663
    约束限制:  无
    取值范围: 无
    默认取值: 无
  cluster_name
    string    参数解释:   批处理作业所在队列 示例: test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  create_time
    integer    参数解释:   Batch的创建时间。是单位为“毫秒”的时间戳 示例: 1747169026784
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  feature
    string    参数解释:  作业特性。表示用户作业使用的Spark镜像类型。 示例: basic
    约束限制:  无
    取值范围: basic：表示使用DLI提供的基础Spark镜像 custom：表示使用用户自定义的Spark镜像 ai：表示使用DLI提供的AI镜像
    默认取值: 无
  id
    string    参数解释:  Batch作业的id 示例: 80ceaaff-3cfc-4162-a56f-70031ea4fa91
    约束限制:  无
    取值范围: 无
    默认取值: 无
  image
    string    参数解释:   自定义镜像。格式为：组织名/镜像名:镜像版本 示例: dli/spark:2.4.8
    约束限制:  格式为：组织名/镜像名:镜像版本的字符串
    取值范围: 无
    默认取值: 无
  kind
    string    参数解释:   批处理作业类型，只支持spark类型参数 示例: spark
    约束限制:  无
    取值范围: spark
    默认取值: 无
  log
    array    参数解释:  显示当前Batch作业的最后10条记录
    约束限制:  无
    取值范围: 无
    默认取值: 无
  name
    string    参数解释:   创建时用户指定的批处理名称，不能超过128个字符 示例: testsparksdhd_smn
    约束限制:  不超过128个字符的字符串
    取值范围: 无
    默认取值: 无
  owner
    string    参数解释:   批处理作业所属用户 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
  proxyUser
    string    参数解释:   批处理作业所属代理用户（资源租户） 示例: tenant1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queue
    string    参数解释:   用于指定队列，填写已创建DLI的队列名 示例: genzy_520
    约束限制:  无
    取值范围: 无
    默认取值: 无
  req_body
    string    参数解释:   请求参数详情 示例: {\"jars\":[],\"pyFiles\":[],\"files\":[],\"modelFiles\":[],\"resources\":[],\"modules\":[],\"groups\":[],\"archives\":[],\"queue\":\"general_0509\",\"name\":\"testsparkjar43535\",\"conf\":{},\"execution_agency_urn\":\"agency\",\"file\":\"obs://qinzhuo/spark-examples_2.11-2.1.0.luxor.jar\",\"args\":[],\"className\":\"org.apache.spark.examples.SparkPi\",\"autoRecovery\":false,\"minRecoveryDelayTime\":10000,\"maxRetryTimes\":20,\"obs_bucket\":\"rain3\",\"feature\":\"basic\",\"spark_version\":\"3.3.1\"}
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  sc_type
    string    参数解释:   计算资源类型。用户自定义时返回CUSTOMIZED 示例: CUSTOMIZED
    约束限制:  无
    取值范围: 无
    默认取值: 无
  spark_version
    string    参数解释:  作业使用spark组件的版本号，在“feature”为“basic”或“ai”时填写，若不填写，则使用默认的spark组件版本号2.3.2 示例: 2.3.2
    约束限制:  无
    取值范围: 无
    默认取值: 2.3.2
  state
    string    参数解释:  Batch作业的状态 示例: starting
    约束限制:  无
    取值范围: starting：正在启动 running：正在执行任务 dead：session已退出 success：session停止成功 recovering：正在恢复
    默认取值: 无
  update_time
    integer    参数解释:   更新时间 示例: 1747362066342
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "appId": "batch-session-83ce2d53-8ae4-4afa-a0e2-e71a7aaa015c:30663",
  "cluster_name": "test",
  "create_time": 1747169026784,
  "feature": "basic",
  "id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "image": "dli/spark:2.4.8",
  "kind": "spark",
  "log": [
    "string"
  ],
  "name": "testsparksdhd_smn",
  "owner": "ei_dlics_d00352431",
  "proxyUser": "tenant1",
  "queue": "genzy_520",
  "req_body": "{\\\"jars\\\":[],\\\"pyFiles\\\":[],\\\"files\\\":[],\\\"modelFiles\\\":[],\\\"resources\\\":[],\\\"modules\\\":[],\\\"groups\\\":[],\\\"archives\\\":[],\\\"queue\\\":\\\"general_0509\\\",\\\"name\\\":\\\"testsparkjar43535\\\",\\\"conf\\\":{},\\\"execution_agency_urn\\\":\\\"agency\\\",\\\"file\\\":\\\"obs://qinzhuo/spark-examples_2.11-2.1.0.luxor.jar\\\",\\\"args\\\":[],\\\"className\\\":\\\"org.apache.spark.examples.SparkPi\\\",\\\"autoRecovery\\\":false,\\\"minRecoveryDelayTime\\\":10000,\\\"maxRetryTimes\\\":20,\\\"obs_bucket\\\":\\\"rain3\\\",\\\"feature\\\":\\\"basic\\\",\\\"spark_version\\\":\\\"3.3.1\\\"}",
  "sc_type": "CUSTOMIZED",
  "spark_version": "2.3.2",
  "state": "starting",
  "update_time": 1747362066342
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
