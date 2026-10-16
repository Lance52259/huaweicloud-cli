# ListFlowLogs

查询提交请求的租户的所有流日志列表，并根据过滤条件进行过滤

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/fl/flow_logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    功能说明：流日志描述
    取值范围：0-255个字符，不能包含“<”和“>”
  --id
    optional    string    query    流日志资源唯一标识
  --limit
    optional    string    query    功能说明：每页返回的个数
    取值范围：0 ~ intmax
  --log_group_id
    optional    string    query    日志组ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --log_store_type
    optional    string    query    功能说明：流日志存储类型
    取值范围：
        lts：存储类型为云日志服务（LTS）。
  --log_topic_id
    optional    string    query    日志主题ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --marker
    optional    string    query    分页查询起始的资源ID，为空时为查询第一页
  --name
    optional    string    query    功能说明：流日志名称
    取值范围：0-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）
  --resource_id
    optional    string    query    resource_type对应资源的唯一ID
  --resource_type
    optional    string    query    功能说明：流日志所属资源类型
    取值范围：支持port、network、vpc 3种类型。
  --status
    optional    string    query    功能说明：流日志状态
    取值范围：
        ACTIVE：开启
        DOWN：关闭
        ERROR：异常故障
  --tenant_id
    optional    string    query    项目ID
  --traffic_type
    optional    string    query    功能说明：流日志采集类型
    取值范围：
        1）all：采集指定资源的全部流量。
        2）accept：采集指定资源允许传入、传出的流量。
        3）reject：采集指定资源拒绝传入、传出的流量。
```

## 请求示例

1. 执行 `hcloud VPC ListFlowLogs/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListFlowLogs/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "id": "value",
    "limit": "value",
    "log_group_id": "value",
    "log_store_type": "value",
    "log_topic_id": "value",
    "marker": "value",
    "name": "value",
    "resource_id": "value",
    "resource_type": "value",
    "status": "value",
    "tenant_id": "value",
    "traffic_type": "value"
  }
}
```

```bash
hcloud VPC ListFlowLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flow_logs.[N].id
    string    流日志资源唯一标识
  flow_logs.[N].name
    string    功能说明：流日志名称
    取值范围：0-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）
  flow_logs.[N].tenant_id
    string    项目ID
  flow_logs.[N].description
    string    功能说明：流日志描述
    取值范围：0-255个字符，不能包含“<”和“>”
  flow_logs.[N].resource_type
    string    功能说明：流日志所属资源类型
    取值范围：支持Port、Network、VPC 类型。
    约束：当resource_type为Port时，Port资源必须是C3、S3、M3三种虚拟机的网卡。
  flow_logs.[N].resource_id
    string    resource_type对应资源的唯一ID
  flow_logs.[N].traffic_type
    string    功能说明：流日志采集类型
    取值范围：
        1）all：采集指定资源的全部流量。
        2）accept：采集指定资源允许传入、传出的流量。
        3）reject：采集指定资源拒绝传入、传出的流量。
  flow_logs.[N].log_group_id
    string    日志组ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  flow_logs.[N].log_topic_id
    string    日志主题ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  flow_logs.[N].log_store_type
    string    功能说明：流日志存储类型
    取值范围：
        lts：存储类型为云日志服务（LTS）。
  flow_logs.[N].created_at
    string    资源创建时间
  flow_logs.[N].updated_at
    string    最近一次更新资源的时间
  flow_logs.[N].admin_state
    boolean    功能说明：流日志管理
    取值范围：若为true，表明开启流日志。若为false，则关闭流日志
  flow_logs.[N].status
    string    功能说明：流日志状态
    取值范围：ACTIVE、DOWN、ERROR
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_logs": [
    {
      "admin_state": true,
      "created_at": "2019-01-14T11:03:02",
      "description": "just a test",
      "id": "35868d55-443e-4d5c-90a4-ac618dc45c1a",
      "log_group_id": "05c4052d-8d14-488f-aa00-19fea5a25fff",
      "log_store_type": "lts",
      "log_topic_id": "a9d7dee7-37d2-4cba-a208-a016252aaa63",
      "name": "flow",
      "resource_id": "05c4052d-8d14-488f-aa00-19fea5a25fde",
      "resource_type": "port",
      "status": "ACTIVE",
      "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
      "traffic_type": "reject",
      "updated_at": "2019-01-14T11:03:02"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
