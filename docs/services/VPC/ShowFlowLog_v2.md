# ShowFlowLog

查询流日志详情

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/fl/flow_logs/{{flowlog_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flowlog_id
    required    string    path    流日志资源唯一标识
```

## 请求示例

```bash
hcloud VPC ShowFlowLog/v2 --cli-profile=profileName --project_id=value --flowlog_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "flow_log": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
