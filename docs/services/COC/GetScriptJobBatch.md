# GetScriptJobBatch

查询：批次详情，分页获取批次中的实例列表。
过滤条件：分页参数

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/script/orders/{{execute_uuid}}/batches/{{batch_index}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --batch_index
    required    integer    path    批次index
  --execute_uuid
    required    string    path    脚本工单的执行Id，取自executeJobScript和ListJobScriptOrders返回体中
  --limit
    required    integer    query    分页参数：每页返回记录个数限制
  --marker
    optional    integer    query    分页参数：上一页最后一个记录id
  --status
    optional    string    query    实例执行状态
    READY：待执行
    PROCESSING：执行中
    ABNORMAL：异常
    CANCELED：已取消
    FINISHED：成功
```

## 请求示例

1. 执行 `hcloud COC GetScriptJobBatch --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC GetScriptJobBatch --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "batch_index": 1,
    "execute_uuid": "value"
  },
  "query": {
    "limit": 1,
    "marker": 1,
    "status": "value"
  }
}
```

```bash
hcloud COC GetScriptJobBatch --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.batch_index
    integer    批次索引，从1开始
  data.total_instances
    integer    批次内执行实例数量
  data.execute_instances.[N].id
    integer    主键id
  data.execute_instances.[N].target_instance.resource_id
    string    实例唯一id
  data.execute_instances.[N].target_instance.provider
    string    资源提供者：ECS。单个脚本工单， 每个实例的provider是一致的
  data.execute_instances.[N].target_instance.region_id
    string    机器所属region的ID
  data.execute_instances.[N].target_instance.type
    string    资源提供者下资源类型，不传默认为CLOUDSERVER
    CLOUDSERVER:CLOUDSERVER类型
  data.execute_instances.[N].target_instance.custom_attributes.[N].key
    string    自定义属性key
  data.execute_instances.[N].target_instance.custom_attributes.[N].value
    string    自定义属性的value
  data.execute_instances.[N].target_instance.agent_sn
    string    agent纳管id。该参数即将废弃，请勿使用。
  data.execute_instances.[N].target_instance.agent_status
    string    agent纳管状态。该参数即将废弃，请勿使用。
  data.execute_instances.[N].target_instance.properties.host_name
    string    主机名
    未校验：长度
  data.execute_instances.[N].target_instance.properties.fixed_ip
    string    内网ip
    未校验：
    格式，长度
  data.execute_instances.[N].target_instance.properties.floating_ip
    string    弹性公网ip
    未校验：
    格式，长度
  data.execute_instances.[N].target_instance.properties.region_id
    string    区域
    未校验：
    长度
  data.execute_instances.[N].target_instance.properties.zone_id
    string    可用区
  data.execute_instances.[N].target_instance.properties.application
    string    CMDB应用，CMDB应用视图才有值。类似管理面的云服务
  data.execute_instances.[N].target_instance.properties.group
    string    CMDB分组，CMDB应用视图才有值。类似管理面的schema
  data.execute_instances.[N].target_instance.properties.project_id
    string    实例的 project_id
    
    需要消费，建议必填
    未校验长度
  data.execute_instances.[N].gmt_created
    integer    创建时间
  data.execute_instances.[N].gmt_finished
    integer    完成时间
  data.execute_instances.[N].execute_costs
    integer    耗时时间，单位:秒
  data.execute_instances.[N].status
    string    实例执行状态
  data.execute_instances.[N].message
    string    实例执行日志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "batch_index": 1,
    "execute_instances": [
      {
        "execute_costs": 311031,
        "gmt_created": 1697946452436,
        "gmt_finished": 1697946763467,
        "id": 1588,
        "message": "Script execution result",
        "status": "CANCELED",
        "target_instance": {
          "agent_sn": "agent_sn",
          "properties": {
            "fixed_ip": "x.x.x.x",
            "host_name": "host_name",
            "region_id": "cn-north-7",
            "zone_id": "cn-north-7c"
          },
          "resource_id": "resource_id"
        }
      }
    ],
    "total_instances": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
