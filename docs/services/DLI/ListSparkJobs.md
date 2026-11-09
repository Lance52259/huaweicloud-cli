# ListSparkJobs

该API用于查询Project下某队列批处理作业的列表。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/batches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_name
    optional    string    query    参数解释:   DLI队列名称，不填写则获取当前Project下所有批处理作业(不推荐使用) 示例: cluster1
    约束限制:  匹配正则表达式'^(?!_)(?![0-9]+$)[A-Za-z0-9_]*$'的字符串
    取值范围: 无
    默认取值: 无
  --end
    optional    integer    query    参数解释:   用于查询开始时间在该时间点之前的作业。时间格式为unix时间戳，单位：毫秒 示例: 156789546456
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --from
    optional    integer    query    参数解释:   起始批处理作业的索引号，默认从0开始 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --job-id
    optional    string    query    参数解释:   批处理作业的ID 示例: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    约束限制:  匹配正则表达式'^[A-Fa-f0-9_-]*$'的字符串
    取值范围: 无
    默认取值: 无
  --job_name
    optional    string    query    参数解释:   批处理作业的名称 示例: dli_test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  --order
    optional    string    query    参数解释:   指定作业排序方式 示例: DURATION_DESC
    约束限制:  无
    取值范围: DURATION_DESC（作业运行时长降序） DURATION_ASC（作业运行时长升序） CREATE_TIME_DESC（作业提交时间降序） CREATE_TIME_ASC（作业提交时间升序）
    默认取值: 无
  --queue_name
    optional    string    query    参数解释:   队列名称 示例: 03923a72-5ace-466a-a573-e8c7b08b8cf3
    约束限制:  匹配正则表达式'^[A-Fa-f0-9_-]*$'的字符串
    取值范围: 无
    默认取值: 无
  --size
    optional    integer    query    参数解释:   查询批处理作业的数量 示例: 1
    约束限制:  无
    取值范围: 无
    默认取值: 100
  --start
    optional    integer    query    参数解释:   用于查询开始时间在该时间点之后的作业。时间格式为unix时间戳，单位：毫秒 示例: 156456784655
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  --state
    optional    string    query    参数解释:   批处理作业的状态 示例: success
    约束限制:  无
    取值范围: starting（批处理作业正在启动） running（批处理作业正在执行任务） dead（批处理作业已退出） success（批处理作业执行成功） recovering（批处理作业正在恢复）
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListSparkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListSparkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "end": 1,
    "from": 1,
    "job-id": "value",
    "job_name": "value",
    "order": "value",
    "queue_name": "value",
    "size": 1,
    "start": 1,
    "state": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    integer    参数解释:   批处理作业的创建时间 示例: 1747169165821
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  from
    integer    参数解释:   起始批处理作业的索引号 示例: 0
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].appId
    string    参数解释:  批处理作业的后台app id 示例: batch-session-1f49b734-757a-419c-9519-7754520cb03c:31309
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].cluster_name
    string    参数解释:  会话所在队列 示例: test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].create_time
    integer    参数解释:  Batch的创建时间。是单位为“毫秒”的时间戳 示例: 1747169165821
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  sessions.[N].duration
    integer    参数解释:   作业运行时长，单位毫秒 示例: 141079
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  sessions.[N].id
    string    参数解释:  Batch作业的id。 示例: 80ceaaff-3cfc-4162-a56f-70031ea4fa91
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].image
    string    参数解释:   自定义镜像。格式为：组织名/镜像名:镜像版本 示例: ceshi/spark_general-x86_64:3.3.1-2.3.8.1020240906885119450448000
    约束限制:  格式为: 组织名/镜像名:镜像版本的字符串
    取值范围: 无
    默认取值: 无
  sessions.[N].kind
    string    参数解释:   批处理作业类型，只支持spark类型参数 示例: spark
    约束限制:  无
    取值范围: spark
    默认取值: 无
  sessions.[N].log.[N]
    array<string>    参数解释:  显示当前Batch作业的最后10条记录
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].name
    string    参数解释:  创建时用户指定的批处理名称，不能超过128个字符 示例: test_pyFiles
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].owner
    string    参数解释:  批处理作业所属用户 示例: ei_dlics_d00352431
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].proxyUser
    string    参数解释:  批处理作业所属代理用户（资源租户） 示例: tenant1
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].queue
    string    参数解释:   用于指定队列，填写已创建DLI的队列名 示例: gen_native
    约束限制:  无
    取值范围: 无
    默认取值: 无
  sessions.[N].req_body
    string    参数解释:   请求参数详情 示例: {\"jars\":[\"spark-examples_2.11-2.4.5-h0.cbu.dli.300.20240725.r1.jar\"],\"pyFiles\":[],\"files\":[],\"modelFiles\":[],\"resources\":[],\"modules\":[],\"groups\":[],\"archives\":[],\"queue\":\"gen0218\",\"name\":\"\",\"conf\":{},\"execution_agency_urn\":\"agency\",\"file\":\"obs://dli-wzy/package/job/spark/longrunning.py\",\"args\":[],\"className\":\"\",\"autoRecovery\":false,\"minRecoveryDelayTime\":10000,\"maxRetryTimes\":20,\"obs_bucket\":\"rain3\",\"image\":\"ceshi/spark_general-x86_64:3.3.1-2.3.8.1020240906885119450448000\",\"feature\":\"custom\",\"spark_version\":\"3.3.1\"}
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  sessions.[N].sc_type
    string    参数解释:   计算资源类型，目前可接受参数A, B, C。如果不指定，则按最小类型创建。 示例: A
    约束限制:  无
    取值范围: A：物理资源：8核32G内存，driverCores：2；executorCores：1；driverMemory：7G；executorMemory：4G；numExecutor：6。 B：16核64G内存,2,2,7G,8G,7。 C：32核128G内存,4,2,15G,8G,14。
    默认取值: 无
  sessions.[N].state
    string    参数解释:  Batch作业的状态 示例: starting
    约束限制:  无
    取值范围: starting：正在启动；running：正在执行任务；dead：session已退出；success：session停止成功；recovering：正在恢复
    默认取值: 无
  sessions.[N].update_time
    integer    参数解释:   更新时间 示例: 1739867996988
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  total
    integer    参数解释:   返回批处理作业的总数 示例: 1
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "from": 0,
  "sessions": [
    {
      "appId": "XX",
      "cluster_name": "XX",
      "create_time": 1572260764758,
      "duration": 1185498,
      "id": "XX",
      "kind": "XX",
      "log": [],
      "name": "test",
      "owner": "XX",
      "proxyUser": "XX",
      "queue": "XX",
      "sc_type": "CUSTOMIZED",
      "state": "dead",
      "update_time": 1572261950256
    }
  ],
  "total": 1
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
