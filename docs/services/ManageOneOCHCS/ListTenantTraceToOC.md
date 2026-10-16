# ListTenantTraceToOC

查询租户侧操作日志数据

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99%|
|可用性| Tier 2|
|数据一致性|最终一致,不一致时长<1 分钟|
|吞吐量|60 次/分钟|
|TP50请求时延|200 ms|
|TP99.9请求时延|2000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/octrace/v3.0/traces`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn。英文是en-us。
  --language
    required    string    query    语言:中文(zh-cn)、英文(en-us)。只能是两者之一。
  --limit
    required    string    query    分页大小，可取值为：0~1000的整数
  --code
    optional    string    query    事件状态码。例：200,400。长度在1-4之间
  --domain_id
    optional    string    query    Domain Id
  --domain_name
    optional    string    query    Domain名称
  --end_time
    optional    integer    query    事件操作开始时间--结束。
  --project_id
    optional    string    query    Project Id
  --project_name
    optional    string    query    Project名称
  --request_id
    optional    string    query    业务请求ID
  --resource_id
    optional    string    query    资源id。例如ecs服务中某个虚拟机的id
  --resource_name
    optional    string    query    资源名称。例如ecs服务中某个虚拟机的名称
  --resource_type
    optional    string    query    发送方资源类型，比如vm，vpn等
  --service_name
    optional    string    query    发送方服务名称，如ECS_01
  --service_type
    optional    string    query    发送方的简写，比如VPC，ECS等
  --sort_dir
    optional    string    query    排序方式：asc 升序, desc 降序
  --sort_key
    optional    string    query    排序字段，可取值为：“trace_name”，“resource_name”， “trace_level”， “trace_result”， “user_name”， “start_time”， “resource_type”， “source_ip”， “resource_type”， “service_type”。
  --source_ip
    optional    string    query    客户端ip
  --start
    optional    string    query    分页起始数据索引
  --start_time
    optional    integer    query    事件操作开始时间--起始。
  --trace_id
    optional    string    query    操作日志表主键
  --trace_name
    optional    string    query    事件名称。
  --trace_rating
    optional    string    query    事件等级
    提示：message
    一般：normal
    警告：warning
    危险：risk
    高危：high_risk
  --trace_result
    optional    string    query    事件结果，只能是下列选择项
    成功：successed
    失败：failed
    处理中：doing
  --trackerName
    optional    string    query    trackerName默认值为system，记录OCC日志时，值为occsystem。不对此值进行校验和约束
  --user_id
    optional    string    query    用户Id
  --user_name
    optional    string    query    用户名称
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListTenantTraceToOC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListTenantTraceToOC --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "code": "value",
    "domain_id": "value",
    "domain_name": "value",
    "end_time": 1,
    "language": "value",
    "limit": "value",
    "project_id": "value",
    "project_name": "value",
    "request_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "service_name": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "source_ip": "value",
    "start": "value",
    "start_time": 1,
    "trace_id": "value",
    "trace_name": "value",
    "trace_rating": "value",
    "trace_result": "value",
    "trackerName": "value",
    "user_id": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS ListTenantTraceToOC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "traces": [
    {
      "api_version": "1.0.0",
      "code": "200",
      "domain_id": "0153585544514adaa038d661bb53dd7d",
      "domain_name": "",
      "end_time": "1453720185798",
      "project_id": "c01219bcef0d40b68611750274da6e08",
      "project_name": "",
      "request": "",
      "request_id": "RouteID-mologinagentwebsite-8-0-180421154901-82",
      "resource_id": "71ce673175024d0495664e525e52bac0",
      "resource_name": "test",
      "resource_type": "VM",
      "response": "",
      "service_type": "ECS",
      "source_ip": "192.168.2.206",
      "time": "1453720185716",
      "trace_ message": "",
      "trace_id": "0153585544514adaa038d661bb53dd7a",
      "trace_name": "",
      "trace_rating": "",
      "trace_result": "successed",
      "trace_type": "",
      "user": "",
      "user_id": "1992c1df9ad6412e9c833032cd70ca8f",
      "user_name": ""
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
