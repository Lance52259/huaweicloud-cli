# CreateFlowLog

创建流日志。
流日志功能可以记录虚拟私有云中的流量信息，帮助您检查和优化安全组和网络ACL防火墙控制规则、监控网络流量、进行网络攻击分析等。
VPC流日志功能需要与云日志服务LTS结合使用，请先在云日志服务中创建日志组和日志主题，然后再创建VPC流日志。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/fl/flow_logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flow_log.log_group_id
    required    string    body    日志组ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --flow_log.log_topic_id
    required    string    body    日志主题ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --flow_log.resource_id
    required    string    body    resource_type对应资源的唯一ID
  --flow_log.resource_type
    required    string    body    功能说明：流日志所属资源类型
    取值范围：支持port、network、vpc 类型。
  --flow_log.traffic_type
    required    string    body    功能说明：流日志采集类型
    取值范围：
        1）all：采集指定资源的全部流量。
        2）accept：采集指定资源允许传入、传出的流量。
        3）reject：采集指定资源拒绝传入、传出的流量。
  --flow_log.description
    optional    string    body    功能说明：流日志描述
    取值范围：0-255个字符，不能包含“<”和“>”
  --flow_log.index_enabled
    optional    boolean    body    功能说明：是否开启日志索引
    取值范围：true，false
  --flow_log.name
    optional    string    body    功能说明：流日志名称
    取值范围：0-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）
```

## 请求示例

1. 执行 `hcloud VPC CreateFlowLog/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateFlowLog/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flow_log": {
      "description": "value",
      "index_enabled": true,
      "log_group_id": "value",
      "log_topic_id": "value",
      "name": "value",
      "resource_id": "value",
      "resource_type": "value",
      "traffic_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateFlowLog/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  flow_log.id
    string    流日志资源唯一标识
  flow_log.name
    string    功能说明：流日志名称
    取值范围：0-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）
  flow_log.tenant_id
    string    项目ID
  flow_log.description
    string    功能说明：流日志描述
    取值范围：0-255个字符，不能包含“<”和“>”
  flow_log.resource_type
    string    功能说明：流日志所属资源类型
    取值范围：支持Port、Network、VPC 类型。
    约束：当resource_type为Port时，Port资源必须是C3、S3、M3三种虚拟机的网卡。
  flow_log.resource_id
    string    resource_type对应资源的唯一ID
  flow_log.traffic_type
    string    功能说明：流日志采集类型
    取值范围：
        1）all：采集指定资源的全部流量。
        2）accept：采集指定资源允许传入、传出的流量。
        3）reject：采集指定资源拒绝传入、传出的流量。
  flow_log.log_group_id
    string    日志组ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  flow_log.log_topic_id
    string    日志主题ID
    请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  flow_log.log_store_type
    string    功能说明：流日志存储类型
    取值范围：
        lts：存储类型为云日志服务（LTS）。
  flow_log.created_at
    string    资源创建时间
  flow_log.updated_at
    string    最近一次更新资源的时间
  flow_log.admin_state
    boolean    功能说明：流日志管理
    取值范围：若为true，表明开启流日志。若为false，则关闭流日志
  flow_log.status
    string    功能说明：流日志状态
    取值范围：ACTIVE、DOWN、ERROR
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "flow_log": {
    "admin_state": true,
    "created_at": "2019-01-14T11:03:02",
    "description": "just a test",
    "id": "f49f00f1-0f15-470a-a8c5-4e879e461c8d",
    "log_group_id": "05c4052d-8d14-488f-aa00-19fea5a25fdd",
    "log_store_type": "lts",
    "log_topic_id": "a9d7dee7-37d2-4cba-a208-a016252aaa63",
    "name": "flowlog",
    "resource_id": "05c4052d-8d14-488f-aa00-19fea5a25fde",
    "resource_type": "port",
    "status": "ACTIVE",
    "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
    "traffic_type": "reject",
    "updated_at": "2019-01-14T11:03:02"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
