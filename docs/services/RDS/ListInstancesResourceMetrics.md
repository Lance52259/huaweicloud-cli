# ListInstancesResourceMetrics

查询监控大盘列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/resource-monitoring`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine
    required    string    query    引擎类型
  --limit
    optional    string    query    查询数据条数
  --offset
    optional    string    query    索引位置，偏移量
  --order
    optional    string    query    排序方式
  --search_field
    optional    string    query    搜索字段
  --sort_field
    optional    string    query    排序字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListInstancesResourceMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstancesResourceMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "limit": "value",
    "offset": "value",
    "order": "value",
    "search_field": "value",
    "sort_field": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListInstancesResourceMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resource_monitoring_infos": [
    {
      "active_connections": "8",
      "cpu": "1",
      "cpu_usage": "12.32",
      "disk_usage": "7.54",
      "engine_name": "postgresql",
      "engine_version": "11.18",
      "id": "0d8b0f192bez22acbc6c2f9966da791ein03",
      "instance_state": {
        "status": "normal",
        "wait_restart_for_params": true
      },
      "iops": "0.31",
      "mem": "2",
      "memory_usage": "15.68",
      "name": "rds_001",
      "qps": "8.25",
      "readonlyInstanceResourceMonitoringInfo": [],
      "slow_sql": "2.3",
      "tps": "1.32",
      "type": "Single"
    },
    {
      "active_connections": "3",
      "cpu": "2",
      "cpu_usage": "22.32",
      "disk_usage": "17.24",
      "engine_name": "postgresql",
      "engine_version": "12.13",
      "id": "a3dwqf192bez22acbc6c2asdz6da791ein03",
      "instance_state": {
        "status": "abnormal",
        "wait_restart_for_params": false
      },
      "iops": "0.51",
      "mem": "4",
      "memory_usage": "25.68",
      "name": "rds_002",
      "qps": "3.25",
      "readonlyInstanceResourceMonitoringInfo": [],
      "slow_sql": "3.2",
      "tps": "4.32",
      "type": "Ha"
    }
  ],
  "total_count": 2
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
