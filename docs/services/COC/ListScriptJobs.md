# ListScriptJobs

查询作业工单列表，分页查询
过滤：创建时间开始，创建时间结束、创建人
返回：id、脚本名称、区域、创建人、创建时间、结束时间、总耗时、状态

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/script/orders`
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
  --creator
    optional    string    query    创建人
  --end_time
    optional    integer    query    创建时间结束
  --limit
    optional    integer    query    分页参数
  --marker
    optional    integer    query    分页参数
  --start_time
    optional    integer    query    创建时间开始
  --status
    optional    string    query    工单状态
    PROCESSING：执行中
    ABNORMAL：异常
    PAUSED：暂停
    CANCELED：已取消
    FINISHED：成功
```

## 请求示例

1. 执行 `hcloud COC ListScriptJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScriptJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "marker": 1,
    "start_time": 1,
    "status": "value"
  }
}
```

```bash
hcloud COC ListScriptJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    总条数
  data.data.[N].order_id
    integer    主键id，对应job_order_do的主键
  data.data.[N].order_name
    string    工单名称
  data.data.[N].execute_uuid
    string    列表跳转到详情时，用这个uuid，对应execute_data_do的execute_uuid
  data.data.[N].gmt_created
    integer    创建时间
  data.data.[N].gmt_finished
    integer    完成时间
  data.data.[N].execute_costs
    integer    执行耗时，单位：秒
  data.data.[N].creator
    string    创建人
  data.data.[N].status
    string    工单状态
  data.data.[N].properties.region_ids
    string    CMDB服务实例区域id，可能有多个
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"data\": {\n        \"total\": 222,\n        \"data\": [\n            {\n                \"order_id\": 74,\n                \"order_name\": \"071201\",\n                \"execute_uuid\": \"SCT20230724201xxxxxxxxxxxx\",\n                \"gmt_created\": 1690200829451,\n                \"gmt_finished\": 1690200850293,\n                \"execute_costs\": 20842,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"CANCELED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 73,\n                \"order_name\": \"071201\",\n                \"execute_uuid\": \"SCT2023072411xxxxxxxxxxxxx\",\n                \"gmt_created\": 1690168434460,\n                \"gmt_finished\": 1690168443277,\n                \"execute_costs\": 8817,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"FINISHED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": xx,\n                \"order_name\": \"xxx\",\n                \"execute_uuid\": \"SCT2023072217181xxxxxxxxxx\",\n                \"gmt_created\": 1690017490247,\n                \"gmt_finished\": null,\n                \"execute_costs\": null,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"ABNORMAL\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 71,\n                \"order_name\": \"patch_730\",\n                \"execute_uuid\": \"SCT2023071915xxxxxxxxxxxxx\",\n                \"gmt_created\": 1689753553241,\n                \"gmt_finished\": 1689753579363,\n                \"execute_costs\": 26122,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"FINISHED\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            },\n            {\n                \"order_id\": 70,\n                \"order_name\": \"111\",\n                \"execute_uuid\": \"SCT2023071915xxxxxxxxxxxxx\",\n                \"gmt_created\": 1689751168547,\n                \"gmt_finished\": null,\n                \"execute_costs\": null,\n                \"creator\": \"xxxxxxxxxxxcontainer1\",\n                \"status\": \"ABNORMAL\",\n                \"properties\": {\n                    \"region_ids\": \"cn-north-7\"\n                }\n            }\n        ]\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
