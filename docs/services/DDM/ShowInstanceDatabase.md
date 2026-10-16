# ShowInstanceDatabase

查询逻辑库详情。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/databases/{{database_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    逻辑库名称
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DDM ShowInstanceDatabase --cli-profile=profileName --project_id=value --database_name=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  shards.[N].data_node_id
    string    物理分片所在RDS的ID。
  shards.[N].physical_db_name
    string    物理分片名称。
  shards.[N].status
    string    物理分片运行状态。
  shards.[N].shard_index
    integer    物理分片序号。
  status
    string    逻辑库状态。
  created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  name
    string    逻辑库名称。
  shard_mode
    string    拆分模式。
  shard_number
    integer    逻辑库分片数。
  data_nodes.[N].id
    string    后端DN的id。
  data_nodes.[N].status
    string    后端DN的状态。
  data_nodes.[N].name
    string    后端DN的名称。
  data_nodes.[N].engine_name
    string    后端DN的引擎名称。
  data_nodes.[N].engine_version
    string    后端DN的引擎版本。
  data_nodes.[N].mem
    integer    后端DN的内存大小。
  data_nodes.[N].cpu
    integer    后端DN的CPU大小。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "created": "2025-02-10T07:18:26+0000",
  "date_nodes": [
    {
      "cpu": 2,
      "engine_name": "mysql",
      "engine_version": "5.7",
      "id": "253883****089960d3fb38161b57in01",
      "mem": 4,
      "name": "mysql*****YwVuVoio6g8AnF5oUH5i",
      "status": "normal"
    }
  ],
  "name": "ddm_db_test",
  "shard_mode": "cluster",
  "shard_number": 2,
  "shards": [
    {
      "data_node_id": "253883d46****d3fb38161b57in01",
      "physical_db_name": "ddm_db_test_0000",
      "shard_index": 0,
      "status": "RUNNING"
    },
    {
      "data_node_id": "253883d4*****9960d3fb38161b57in01",
      "physical_db_name": "ddm_db_test_0001",
      "shard_index": 1,
      "status": "RUNNING"
    }
  ],
  "status": "RUNNING",
  "updated": "2025-02-10T07:18:26+0000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.290015",
  "error_msg": "Failed to process the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
