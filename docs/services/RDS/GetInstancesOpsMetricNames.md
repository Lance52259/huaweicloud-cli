# GetInstancesOpsMetricNames

查询实例CES监控指标名称列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/metric-names`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --metric_group
    required    string    query    **参数解释**：
    
    监控指标分组名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - realtimeMetric（实时指标）
    - highRequest（高请求指标）
    - slowSql（慢SQL指标）
    - lockWait（锁等待指标）
    - diskLimit（磁盘限制指标）
    - memoryLimit（内存限制指标）
    - importantMetric（重要指标）
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud RDS GetInstancesOpsMetricNames --cli-profile=profileName --project_id=value --instance_id=value --metric_group=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dim": "rds_cluster_id",
  "metrics": [
    {
      "filter": "average",
      "metric": "rds001_cpu_util",
      "name": "cpu_usage"
    },
    {
      "filter": "average",
      "metric": "rds007_conn_active_count",
      "name": "active_connections"
    },
    {
      "filter": "average",
      "metric": "rds008_qps",
      "name": "qps"
    },
    {
      "filter": "average",
      "metric": "rds009_tps",
      "name": "tps"
    },
    {
      "filter": "average",
      "metric": "rds013_innodb_reads",
      "name": "InnoDB_read_throughput"
    },
    {
      "filter": "average",
      "metric": "rds014_innodb_writes",
      "name": "InnoDB_write_throughput"
    },
    {
      "filter": "average",
      "metric": "rds_long_transaction",
      "name": "long_transaction_metrics"
    },
    {
      "filter": "average",
      "metric": "rds049_disk_read_throughput",
      "name": "disk_read_throughput"
    },
    {
      "filter": "average",
      "metric": "rds050_disk_write_throughput",
      "name": "disk_write_throughput"
    },
    {
      "filter": "average",
      "metric": "rds074_slow_queries",
      "name": "number_of_slow_SQL"
    }
  ],
  "namespace": "SYS.RDS"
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
