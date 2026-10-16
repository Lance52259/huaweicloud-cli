# SearchSgcComputeDimensions

获取计算维度成本列表信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/costmgmt/{{instance_id}}/{{workspace_id}}/compute-dimension`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --workspace_id
    required    string    path    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --limit
    optional    integer    query    返回数据条数，表示页大小
  --name
    optional    string    query    节点实例名称或脚本名称
  --node_creator_name
    optional    string    query    节点实例创建者name
  --node_type
    optional    string    query    节点类型，HIVE SQL, SparkSQL, Spark, Flink SQL, MRS Flink Job, DWS SQL为支持的枚举节点类型
  --offset
    optional    integer    query    偏移量
  --order_by
    optional    string    query    排序规则，示例priority ASC表示按照优先级升序排序,priority DESC表示按照优先级降序排序
  --type
    optional    integer    query    类型，0表示节点实例,1表示脚本,2表示节点的测试运行,成本管理页面对于0和2的情况均展示为节点实例
```

## 请求示例

1. 执行 `hcloud DataArtsStudio SearchSgcComputeDimensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio SearchSgcComputeDimensions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "node_creator_name": "value",
    "node_type": "value",
    "offset": 1,
    "order_by": "value",
    "type": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchSgcComputeDimensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  computes.[N].node_instance_id
    string    节点实例ID
  computes.[N].name
    string    节点名称或脚本名称
  computes.[N].type
    integer    类型,用于区分节点实例和脚本
  computes.[N].node_type
    string    节点类型
  computes.[N].job_id
    integer    作业id
  computes.[N].job_instance_id
    integer    作业实例id
  computes.[N].job_name
    string    作业名称
  computes.[N].start_time_ms
    integer    节点实例启动时间,单位毫秒
  computes.[N].end_time_ms
    integer    节点实例结束时间,单位毫秒
  computes.[N].execute_time_ms
    integer    节点实例执行时长,单位毫秒
  computes.[N].status
    string    节点实例状态
  computes.[N].last_start_time_ms
    integer    节点实例上次执行开始时间,单位毫秒
  computes.[N].last_end_time_ms
    integer    节点实例上次执行结束时间,单位毫秒
  computes.[N].cpu_resource_consumption_value
    integer    cpu消耗值
  computes.[N].cpu_unit
    string    cpu消耗单位
  computes.[N].memory_resource_consumption_value
    integer    内存消耗值
  computes.[N].memory_unit
    string    内存消耗单位
  computes.[N].last_cpu_resource_consumption_value
    integer    上次cpu消耗值
  computes.[N].last_cpu_unit
    string    上次cpu消耗单位
  computes.[N].last_memory_resource_consumption_value
    integer    上次内存消耗值
  computes.[N].last_memory_unit
    string    上次内存消耗单位
  computes.[N].creator
    string    节点实例创建者name
  computes.[N].warehouse_time_ms
    integer    数据入库时间,单位毫秒
  computes.[N].extended_fields
    string    扩展字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "computes": [
    {
      "cpu_resource_consumption_value": 43000,
      "cpu_unit": "cpu*ms",
      "creator": "ei_dlf_l00341563",
      "end_time_ms": 1714054929000,
      "execute_time_ms": 69000,
      "extended_fields": "{}",
      "job_id": 28286,
      "job_instance_id": 587140,
      "job_name": "job_hive_sql_zhj",
      "last_cpu_resource_consumption_value": 41000,
      "last_cpu_unit": "cpu*ms",
      "last_end_time_ms": 1714054187000,
      "last_memory_resource_consumption_value": 100547000,
      "last_memory_unit": "byte*ms",
      "last_start_time_ms": 1714054120000,
      "memory_resource_consumption_value": 105264000,
      "memory_unit": "byte*ms",
      "name": "hive_zhj_api",
      "node_instance_id": "1390351",
      "node_type": "HIVE SQL",
      "start_time_ms": 1714054860000,
      "status": "success",
      "type": 0,
      "warehouse_time_ms": 1714122510993
    },
    {
      "cpu_resource_consumption_value": 44000,
      "cpu_unit": "cpu*ms",
      "creator": "ei_dlf_l00341563",
      "end_time_ms": 1714054716316,
      "execute_time_ms": 57257,
      "extended_fields": "{}",
      "job_id": null,
      "job_instance_id": null,
      "job_name": null,
      "last_cpu_resource_consumption_value": 39000,
      "last_cpu_unit": "cpu*ms",
      "last_end_time_ms": 1714054042231,
      "last_memory_resource_consumption_value": 92745000,
      "last_memory_unit": "byte*ms",
      "last_start_time_ms": 1714053990866,
      "memory_resource_consumption_value": 106741000,
      "memory_unit": "byte*ms",
      "name": "hive_zhj_api",
      "node_instance_id": "ff8080818f159bb1018f159e81010000",
      "node_type": "HIVE SQL",
      "start_time_ms": 1714054659059,
      "status": "success",
      "type": 1,
      "warehouse_time_ms": 1714122510962
    }
  ],
  "count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
