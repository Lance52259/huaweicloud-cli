# SaveTenantTrace

记录操作日志数据的接口，供其他服务调用，需要验证token

  |SLA项|定义|
  |-----|-----|
  |请求成功率| ≥ 99%|
  |可用性| Tier 2|
  |数据一致性|最终一致,不一致时长<1 分钟|
  |吞吐量|34 次/分钟|
  |TP50请求时延|200 ms|
  |TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{projectId}}/{{trackerName}}/trace`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --projectId
    required    string    path    projectId 与token中的projectId保持一致，token中没有时管理服务传固定值MO,长度在1-64之间
  --trackerName
    required    string    path    trackerName默认值为system，记录OCC日志时，值为occsystem。不对此值进行校验和约束
  --[N].api_version
    optional    string    body    发送方接口的版本。长度在0-64之间,包含字母、数字、中划线、点号、下划线
  --[N].code
    optional    integer    body    事件状态码。例：200,400。4位以内的正整数。
  --[N].end_time
    optional    integer    body    事件操作结束时间的毫秒数，不小于0，不能小于起始时间。
  --[N].extension_info
    optional    string    body    扩展属性。长度在0-65535之间,格式为json字符串,其中可包含vdc_name与azone_name
  --[N].invoke_trace_id
    optional    string    body    调用链ID。长度在0-2048之间
  --[N].location_info
    optional    string    body    运维侧的定位信息。长度在0-65535之间
  --[N].log_type
    optional    string    body    日志类型(tenant:租户日志,secure:安全日志,system:系统日志,operation操作日志)
  --[N].message
    optional    string    body    事件详情（英文）。长度在0-65535之间
  --[N].request
    optional    string    body    事件请求内容。长度在0-65535之间，当前设置为空。
  --[N].request_id
    optional    string    body    业务请求ID。长度在0-2048之间
  --[N].resource_id
    optional    string    body    资源id。例如ecs服务中某个虚拟机的id,长度在0-512之间
  --[N].resource_name
    optional    string    body    资源名称(英文)。例如ecs服务中某个虚拟机的名称,长度在0-512之间
  --[N].resource_name_cn
    optional    string    body    资源名称(中文)。例如ecs服务中某个虚拟机的名称,长度在0-512之间
  --[N].resource_type
    optional    string    body    发送方资源类型，比如vm，vpn等,长度在0-64之间
  --[N].response
    optional    string    body    事件响应内容。长度在0-65535之间
  --[N].service_name
    optional    string    body    发送方服务名称，如ECS_01。长度在0-64之间
  --[N].service_type
    optional    string    body    发送方的简写，比如VPC，ECS等,长度在1-64之间
  --[N].source_ip
    optional    string    body    客户端ip。长度在0-128之间
  --[N].time
    optional    integer    body    事件操作开始时间的毫秒数，不小于0
  --[N].trace_message_cn
    optional    string    body    事件详情（中文）。长度在0-65535之间
  --[N].trace_name
    optional    string    body    事件名称（英文）。比如:startServer, shutDown等,长度在1-128之间
  --[N].trace_name_cn
    optional    string    body    事件名称（中文）。比如:开机, 关机等,长度在0-64之间
  --[N].trace_rating
    optional    string    body    事件等级,取值为：
      提示：message
      一般：normal
      警告：warning
      危险：risk
      高危：high_risk
  --[N].trace_result
    optional    string    body    事件结果,取值为：
       成功：successed
       失败：failed
       处理中：doing
  --[N].trace_type
    optional    string    body    事件发生源头类型,取值为：
      ConsoleAction：标识从Console来的请求，认为是页面操作。
      ApiCall：标识从外部APIGateway来的请求，认为是开放API调用
      SystemAction：标示系统内部主动产生的资源变动，非租户请求。比如：AS定时触发调用ECS创建虚拟机。
  --[N].user
    optional    string    body    本次请求发起用户详情。格式为json字符串,其中可包含name,id,domain信息domain信息亦为json字符串包含name和id长度在0-2048之间
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS SaveTenantTrace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS SaveTenantTrace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "code": 1,
    "end_time": 1,
    "extension_info": "value",
    "invoke_trace_id": "value",
    "location_info": "value",
    "log_type": "value",
    "message": "value",
    "request": "value",
    "request_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_name_cn": "value",
    "resource_type": "value",
    "response": "value",
    "service_name": "value",
    "service_type": "value",
    "source_ip": "value",
    "time": 1,
    "trace_message_cn": "value",
    "trace_name": "value",
    "trace_name_cn": "value",
    "trace_rating": "value",
    "trace_result": "value",
    "trace_type": "value",
    "user": "value"
  },
  "path": {
    "projectId": "value",
    "trackerName": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS SaveTenantTrace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "traceId": [
    "0153585544514adaa038d661bb53dd7a",
    "0153585544514adaa038d661bb53dd7a"
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
