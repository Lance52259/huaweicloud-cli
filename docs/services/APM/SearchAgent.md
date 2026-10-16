# SearchAgent

该接口用于搜索应用下所有探针情况。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/agent-mgr/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --page
    required    integer    body    需要查询的页码，最小数为1。
  --region
    required    string    body    region英文名称。
  --env_id
    optional    integer    body    环境id
  --keyword
    optional    string    body    关键字。
  --order_by_status
    optional    string    body    是否按照采集状态排序,默认不填则不按状态排序，填y则按照状态排序。
  --page_size
    optional    integer    body    查询结果每页最多显示的条数。
  --status
    optional    string    body    探针状态。
```

## 请求示例

1. 执行 `hcloud APM SearchAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchAgent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "env_id": 1,
    "keyword": "value",
    "order_by_status": "value",
    "page": 1,
    "page_size": 1,
    "region": "value",
    "status": "value"
  }
}
```

```bash
hcloud APM SearchAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_page
    integer    总页数。
  total_count
    integer    总个数。
  online_count
    integer    正常个数。
  offline_count
    integer    心跳异常个数。
  disable_count
    integer    被关闭的个数。
  agent_info_list.[N].instance_id
    integer    实例id。
  agent_info_list.[N].business_name
    string    应用名称。
  agent_info_list.[N].business_id
    integer    应用id。
  agent_info_list.[N].app_name
    string    组件名称。
  agent_info_list.[N].host_name
    string    主机名称。
  agent_info_list.[N].instance_name
    string    实例名称。
  agent_info_list.[N].ip_address
    string    主机ip地址。
  agent_info_list.[N].env_id
    integer    环境ID。
  agent_info_list.[N].agent_version
    string    Javaagent版本。
  agent_info_list.[N].last_heartbeat
    integer    最后心跳时间。
  agent_info_list.[N].register_time
    integer    注册时间。
  agent_info_list.[N].last_modify_user_id
    string    最后修改用户id。
  agent_info_list.[N].instance_status
    integer    实例状态。
  agent_info_list.[N].last_modify_user_name
    string    最后修改用户名称。
  agent_info_list.[N].last_modify_time
    integer    最后修改时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_info_list": [
    {
      "agent_version": "2.1.16",
      "app_name": "apm-data-deliver/cn-east-204",
      "business_id": null,
      "business_name": "LubanApm",
      "env_id": 1105,
      "host_name": "szv*******1",
      "instance_id": 5298,
      "instance_name": "default",
      "instance_status": 0,
      "ip_address": "*.*.*.*",
      "last_heartbeat": 1669684246000,
      "last_modify_time": 1667839085000,
      "last_modify_user_id": "70iWY********VHVd",
      "last_modify_user_name": "yWX",
      "register_time": 1657762671000
    }
  ],
  "disable_count": 0,
  "offline_count": 0,
  "online_count": 1,
  "total_count": 1,
  "total_page": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
