# ShowQueue

该API用于列出该project下指定的队列详情。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/queues/{{queue_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_name
    required    string    path    指定查询的队列名称。
```

## 请求示例

```bash
hcloud DLI ShowQueue --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  chargingMode
    integer    队列的收费模式。
    “1”表示按照CU时收费。
    “2”表示按照包年包月收费。
  create_time
    integer    创建队列的时间。是单位为“毫秒”的时间戳。
  cu_scale_in_limit
    integer    当前队列弹性扩缩容的CU值下限。
  cu_scale_out_limit
    integer    当前队列弹性扩缩容的CU值上限。
  cu_spec
    integer    队列的规格大小。对于包周期队列，表示包周期部分的CU值；对于按需队列，表示用户购买队列时的初始值。
  cuCount
    integer    与队列绑定的最小计算单元个数。设置值当前只支持16，64，256。
  default_flink_jar_version
    string    队列默认的Flink JAR版本。
  default_flink_sql_version
    string    队列默认的Flink SQL版本。
  default_hetu_engine_version
    string    队列默认的HetuEngine版本。
  default_spark_version
    string    队列默认的Spark版本。
  description
    string    队列描述信息。
  elastic_resource_pool_name
    string    弹性资源池名称。
  enterprise_project_id
    string    企业项目ID。"0”表示default，即默认的企业项目。
    说明：
    开通了企业管理服务的用户可设置该参数绑定指定的项目。
  is_success
    boolean    请求执行是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  owner
    string    创建队列的用户。
  queue_id
    integer    队列ID。
  queueName
    string    队列名称。说明：队列名称不区分大小写，系统会自动转换为小写。
  queueType
    string    队列类型。sql/general/all, 如果不指定，默认为“sql”。
  resource_id
    string    队列的资源ID。
  resource_mode
    integer    队列类型。
    0：共享队列
    1：专属队列
  resource_type
    string    资源类型。
    vm：ecf集群
    container：容器化集群（k8s）
  support_flink_jar_versions.[N]
    array<string>    队列支持的Flink JAR版本。
  support_flink_sql_versions.[N]
    array<string>    队列支持的Flink SQL版本。
  support_hetu_engine_versions.[N]
    array<string>    队列支持的HetuEngine版本。
  support_spark_versions.[N]
    array<string>    队列支持的Spark版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charging_mode": 1,
  "create_time": 1559529407904,
  "cu_count": 16,
  "cu_scale_in_limit": "",
  "cu_scale_out_limit": "",
  "cu_spec": 16,
  "description": "test0",
  "enterprise_project_id": "0",
  "is_success": true,
  "message": "",
  "owner": "ei_dlics_c00228924",
  "queue_name": "carbon",
  "queue_type": "sql",
  "resource_id": "3fa02d0e-8a6a-4ad8-bc22-b1053a5124e6",
  "resource_mode": 0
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
