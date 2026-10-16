# ShowClusterSetting

查询集群配置

- 云服务：CloudTable（CloudTable）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言类型
  --cluster_id
    required    string    path    项目ID
```

## 请求示例

```bash
hcloud CloudTable ShowClusterSetting --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  parm_status
    integer    集群参数生效状态：0、未更改
    1、未应用
    2、应用中
    3、已应用
    4、应用失败
  parameter_info.[N].id
    string    参数ID
  parameter_info.[N].name
    string    配置名称
  parameter_info.[N].default_value
    string    默认值
  parameter_info.[N].value_type
    string    配置值类型
  parameter_info.[N].running_value
    string    集群当前运行的配置值
  parameter_info.[N].unit
    string    单位
  parameter_info.[N].reboot
    boolean    是否需要重启生效
  parameter_info.[N].value_range
    string    配置值取值范围
  parameter_info.[N].description
    string    配置描述信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "parameter_info": [
    {
      "default_value": "1",
      "description": "thread_compaction_des",
      "id": "1d5ae2cf-45ea-45b8-a45e-b9de3af9ea41",
      "name": "hbase.regionserver.thread.compaction.small",
      "reboot": true,
      "running_value": "1",
      "unit": "--",
      "value_range": "[1,20]",
      "value_type": "integer"
    },
    {
      "default_value": "0.4",
      "description": "global_memstore_size_des",
      "id": "27508fbd-dbc4-46ce-8c39-5b76517432ed",
      "name": "hbase.regionserver.global.memstore.size",
      "reboot": true,
      "running_value": "0.4",
      "unit": "--",
      "value_range": "(0,0.8)",
      "value_type": "decimal"
    },
    {
      "default_value": "60",
      "description": "hstore_blockingStoreFiles_des",
      "id": "2e46b1bd-d77d-4b82-a9a2-71ad1d6ba577",
      "name": "hbase.hstore.blockingStoreFiles",
      "reboot": true,
      "running_value": "60",
      "unit": "--",
      "value_range": "[1,2147483647]",
      "value_type": "integer"
    },
    {
      "default_value": "60000",
      "description": "client_scanner_period_des",
      "id": "31abc744-ead8-411d-af32-f98bb249f540",
      "name": "hbase.client.scanner.timeout.period",
      "reboot": true,
      "running_value": "60000",
      "unit": "millisecond",
      "value_range": "[1,2147483647]",
      "value_type": "integer"
    },
    {
      "default_value": "0.2",
      "description": "hfile_block_cache_size_des",
      "id": "3fed1e81-9f44-4688-9b3a-cb1f53dd7735",
      "name": "hfile.block.cache.size",
      "reboot": true,
      "running_value": "0.2",
      "unit": "--",
      "value_range": "(0,0.8)",
      "value_type": "decimal"
    },
    {
      "default_value": "100",
      "description": "handler_count_des",
      "id": "5fffdba2-675f-41bf-9b47-906b9246ff95",
      "name": "hbase.regionserver.handler.count",
      "reboot": true,
      "running_value": "100",
      "unit": "--",
      "value_range": "[1,300]",
      "value_type": "integer"
    },
    {
      "default_value": "50",
      "description": "metahandler_count_des",
      "id": "661a69a4-e9dc-4107-b608-3ffad6866015",
      "name": "hbase.regionserver.metahandler.count",
      "reboot": true,
      "running_value": "50",
      "unit": "--",
      "value_range": "[1,100]",
      "value_type": "integer"
    },
    {
      "default_value": "0.5",
      "description": "callqueue_read_ratio_des",
      "id": "89c573eb-72fe-446a-8db5-00e1881569b3",
      "name": "hbase.ipc.server.callqueue.read.ratio",
      "reboot": true,
      "running_value": "0.5",
      "unit": "--",
      "value_range": "[0,1]",
      "value_type": "decimal"
    },
    {
      "default_value": "2",
      "description": "hstore_flusher_count_des",
      "id": "9ea7cf3b-f7bc-4906-82fc-a83c328a1be5",
      "name": "hbase.hstore.flusher.count",
      "reboot": true,
      "running_value": "2",
      "unit": "--",
      "value_range": "[1,10]",
      "value_type": "integer"
    }
  ],
  "parm_status": 0
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CloudTable.0140",
  "error_msg": "Invalid parameter project id or cluster id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
