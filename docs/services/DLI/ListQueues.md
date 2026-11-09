# ListQueues

该API用于列出该project下所有的队列。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/queues`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --queue_type
    optional    string    query    参数解释:  队列的类型 示例: sql
    约束限制:  无
    取值范围: sql, general, all
    默认取值: sql
  --tags
    optional    string    query    参数解释: 查询根据标签进行过滤 示例: taga=tagb,owner=ph
    约束限制:  符合“key1=value1,key2=value2”的字符串
    取值范围: 无
    默认取值: 无
  --with-charge-info
    optional    boolean    query    是否返回收费信息 示例: true
    约束限制:  无
    取值范围: true, false
    默认取值: 无
  --with-priv
    optional    boolean    query    是否返回权限信息 示例: true
    约束限制:  无
    取值范围: true, false
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListQueues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListQueues --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "queue_type": "value",
    "tags": "value",
    "with-charge-info": true,
    "with-priv": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListQueues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    参数解释: 请求执行是否成功。“true”表示请求执行成功 示例: true
    约束限制:  无
    取值范围: 无
    默认取值: 无
  message
    string    参数解释: 系统提示信息，执行成功时，信息可能为空 示例: test
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].charging_mode
    integer    参数解释: 队列的收费模式。 “1”表示按照CU时收费。 “2”表示按照包年包月收费。 示例: 16
    约束限制:  无
    取值范围: 1, 2
    默认取值: 无
  queues.[N].cidr_in_mgntsubnet
    string    参数解释: 管理子网的网段 示例: 10.23.128.0/24
    约束限制:  符合网段格式的字符串
    取值范围: 无
    默认取值: 无
  queues.[N].cidr_in_subnet
    string    参数解释: 子网网段 示例: 10.23.128.0/24
    约束限制:  符合网段格式的字符串
    取值范围: 无
    默认取值: 无
  queues.[N].cidr_in_vpc
    string    参数解释: 队列的虚拟私有云（VPC）的网段。建议使用网段：10.0.0.0/8~28，172.16.0.0/12~28，192.168.0.0/16~28 示例: 10.0.0.0/8
    约束限制:  符合网段格式的字符串
    取值范围: 无
    默认取值: 无
  queues.[N].create_time
    integer    参数解释: 创建队列的时间。是单位为“毫秒”的时间戳 示例: 1553168198000
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  queues.[N].cu_count
    integer    参数解释: 与该队列绑定的计算单元数，即当前队列的CU数 示例: 16
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  queues.[N].cu_scale_in_limit
    integer    参数解释: 当前队列弹性扩缩容的CU值下限 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  queues.[N].cu_scale_out_limit
    integer    参数解释: 当前队列弹性扩缩容的CU值上限 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  queues.[N].cu_spec
    integer    参数解释: 队列的规格大小。对于包周期队列，表示包周期部分的CU值；对于按需队列，表示用户购买队列时的初始值 示例: 0
    约束限制:  无
    取值范围: 大于等于0的整数
    默认取值: 无
  queues.[N].default_flink_jar_version
    string    参数解释: 队列默认的Flink JAR版本 示例: 1.17
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].default_flink_sql_version
    string    参数解释: 队列默认的Flink SQL版本 示例: 1.17
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].default_hetu_engine_version
    string    参数解释: 队列默认的HetuEngine版本 示例: 2.1.0
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].default_spark_version
    string    参数解释: 队列默认的Spark版本 示例: 2.4.5
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].description
    string    参数解释: 队列描述信息 示例: des
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].elastic_resource_pool_name
    string    参数解释: 弹性资源池名称 示例: dli_pool_0509
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].engine
    string    参数解释: 引擎 示例: spark
    约束限制:  无
    取值范围: spark, hetuEngine
    默认取值: 无
  queues.[N].enterprise_project_id
    string    参数解释: 企业项目ID。0”表示default，即默认的企业项目。说明：开通了企业管理服务的用户可设置该参数绑定指定的项目。 示例: 0
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].feature
    string    参数解释: 队列特性 示例: basic
    约束限制:  无
    取值范围: basic（基础型） ai（AI增强型，仅SQL的x86_64专属队列支持选择）
    默认取值: basic
  queues.[N].is_restarting
    boolean    参数解释: 是否在重启状态。默认值为“false” 示例: false
    约束限制:  无
    取值范围: true,false
    默认取值: false
  queues.[N].labels
    string    参数解释: 队列的标签信息，目前只支持设置跨az配置，multi_az=2 示例: {\"multi_az\":\"2\"}
    约束限制:  符合Json格式的字符串
    取值范围: 无
    默认取值: 无
  queues.[N].owner
    string    参数解释: 创建队列的用户 示例: ei_dlics_c00228924
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].platform
    string    参数解释: 队列计算资源的cpu架构 示例: 0
    约束限制:  符合cpu架构格式的字符串
    取值范围: 无
    默认取值: 无
  queues.[N].queue_id
    integer    参数解释: 队列ID 示例: 10
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].queue_name
    string    参数解释: 队列名称 示例: datasource_connection
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].queue_resource_type
    string    参数解释: 队列所属资源类型 示例: vm
    约束限制:  无
    取值范围: vm container
    默认取值: 无
  queues.[N].queue_type
    string    参数解释: 队列的类型 示例: sql
    约束限制:  无
    取值范围: sql, general, all
    默认取值: all
  queues.[N].resource_id
    string    参数解释: 队列的资源ID 示例: 26afb850-d3c9-42c1-81c0-583d1163e80f
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].resource_mode
    integer    参数解释: 队列类型。0：共享队列,1：专属队列 示例: 0
    约束限制:  无
    取值范围: 0,1
    默认取值: 无
  queues.[N].support_flink_jar_versions.[N]
    array<string>    参数解释: 队列支持的Flink JAR版本 示例: [1.17]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].support_flink_sql_versions.[N]
    array<string>    参数解释: 队列支持的Flink SQL版本 示例: [1.17]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].support_hetu_engine_versions.[N]
    array<string>    参数解释: 队列支持的HetuEngine版本 示例: [2.1.0]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].support_opensource_flink_versions.[N]
    array<string>    参数解释: 支持的flink版本列表 示例: [1.12, 1.15]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].support_spark_versions.[N]
    array<string>    参数解释: 队列支持的Spark版本 示例: [2.4.5]
    约束限制:  无
    取值范围: 无
    默认取值: 无
  queues.[N].used_cu
    number    参数解释: 队列已使用的cu 示例: 6.0
    约束限制:  无
    取值范围: 大于等于0
    默认取值: 无
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "test",
  "queues": [
    {
      "charging_mode": 1,
      "cidr_in_mgntsubnet": "10.23.128.0/24",
      "cidr_in_subnet": "10.23.128.0/24",
      "cidr_in_vpc": "10.0.0.0/8",
      "create_time": 1553168198000,
      "cu_count": 16,
      "cu_scale_in_limit": 0,
      "cu_scale_out_limit": 0,
      "cu_spec": 0,
      "default_flink_jar_version": 1.17,
      "default_flink_sql_version": 1.17,
      "default_hetu_engine_version": "2.1.0",
      "default_spark_version": "2.4.5",
      "description": "des",
      "elastic_resource_pool_name": "dli_pool_0509",
      "engine": "spark",
      "enterprise_project_id": "0",
      "feature": "basic",
      "is_restarting": false,
      "labels": {
        "\\\"multi_az\\\":\\\"2\\\"": null
      },
      "owner": "ei_dlics_c00228924",
      "platform": "x86_64",
      "queue_id": 10,
      "queue_name": "datasource_connection",
      "queue_resource_type": "vm",
      "queue_type": "sql",
      "resource_id": "26afb850-d3c9-42c1-81c0-583d1163e80f",
      "resource_mode": 0,
      "support_flink_jar_versions": [
        1.17
      ],
      "support_flink_sql_versions": [
        1.17
      ],
      "support_hetu_engine_versions": [
        "2.1.0"
      ],
      "support_opensource_flink_versions": [
        1.12,
        1.15
      ],
      "support_spark_versions": [
        "2.4.5"
      ],
      "used_cu": 6
    }
  ]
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
