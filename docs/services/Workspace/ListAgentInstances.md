# ListAgentInstances

查询 Agent 实例列表，支持多条件筛选、排序和分页。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_status
    optional    array<string>    query    Agent 运行状态，支持多选（OR 逻辑）：
    - UNREACHABLE：连续3次心跳丢失（90秒无上报），触发告警
    - ERROR：Agent进程健康检查连续失败3次或进程异常退出，尝试自动重启
    - OFFLINE：桌面关机或重建中，停止心跳检测
    - RUNNING：心跳正常且Agent进程健康检查通过
  --agent_version
    optional    string    query    Agent 版本号（精确搜索）
  --ai_agent_type
    optional    array<string>    query    Agent 类型，支持多选（OR 逻辑）：OpenClaw / OfficeClaw / HermesAgent
  --channel_config_status
    optional    array<string>    query    通道配置状态，支持多选（OR 逻辑）：
    - UNCONFIGURED：未配置
    - APPLYING：配置中
    - CONFIGURED：已配置
    - FAILED：配置失败
  --create_time_end
    optional    string    query    创建时间范围-结束
  --create_time_start
    optional    string    query    创建时间范围-开始
  --desktop_connection
    optional    array<string>    query    桌面连接状态，支持多选（OR 逻辑）：
    - UNREGISTER：桌面未注册（关机后也会出现）
    - REGISTERED：桌面已注册，等待用户连接
    - CONNECTED：用户已连接，正在使用桌面
    - DISCONNECTED：桌面与客户端断开会话
  --desktop_id
    optional    string    query    云桌面 ID（精确搜索）
  --desktop_status
    optional    array<string>    query    桌面运行状态，支持多选（OR 逻辑）：
    - ACTIVE：运行中
    - SHUTOFF：已关机
    - HIBERNATED：已休眠
    - ERROR：故障
  --instance_id
    optional    string    query    实例 ID（精确搜索）
  --instance_name
    optional    string    query    实例名称（模糊搜索）
  --limit
    optional    integer    query    每页条数
  --model_config_status
    optional    array<string>    query    模型配置状态，支持多选（OR 逻辑）：
    - UNCONFIGURED：未配置
    - APPLYING：配置中
    - CONFIGURED：已配置
    - FAILED：配置失败
  --model_group_id
    optional    string    query    已授权的模型分组 ID（单选）
  --offset
    optional    integer    query    偏移量，从0开始
  --region_id
    optional    array<string>    query    区域 ID，支持多选（OR 逻辑）
  --risk_type
    optional    array<string>    query    风险类型过滤，支持多选（OR 逻辑）：
    - MODEL_CONFIG_INCONSISTENT：模型配置不一致
    - IM_CHANNEL_CONFIG_INCONSISTENT：IM通道配置不一致
  --sort_field
    optional    string    query    排序字段：create_time（默认）/ instance_name / agent_status / heartbeat_time
  --sort_order
    optional    string    query    排序方向：DESC（默认）/ ASC
  --tags
    optional    string    query    标签过滤，格式：key1=val1,key2=val2，多个键值对用逗号分隔
```

## 请求示例

1. 执行 `hcloud Workspace ListAgentInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListAgentInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "agent_status": [
      "value1"
    ],
    "agent_version": "value",
    "ai_agent_type": [
      "value1"
    ],
    "channel_config_status": [
      "value1"
    ],
    "create_time_end": "value",
    "create_time_start": "value",
    "desktop_connection": [
      "value1"
    ],
    "desktop_id": "value",
    "desktop_status": [
      "value1"
    ],
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "model_config_status": [
      "value1"
    ],
    "model_group_id": "value",
    "offset": 1,
    "region_id": [
      "value1"
    ],
    "risk_type": [
      "value1"
    ],
    "sort_field": "value",
    "sort_order": "value",
    "tags": "value"
  }
}
```

```bash
hcloud Workspace ListAgentInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_instances.[N].id
    string    主键 ID
  agent_instances.[N].instance_id
    string    Agent 实例 ID
  agent_instances.[N].instance_name
    string    实例名称
  agent_instances.[N].desktop_id
    string    关联云桌面 ID
  agent_instances.[N].region_id
    string    区域 ID
  agent_instances.[N].ai_agent_type
    string    Agent 类型
  agent_instances.[N].agent_status
    string    Agent 运行状态：
    - UNREACHABLE：连续3次心跳丢失（90秒无上报），触发告警
    - ERROR：Agent进程健康检查连续失败3次或进程异常退出，尝试自动重启
    - OFFLINE：桌面关机或重建中，停止心跳检测
    - RUNNING：心跳正常且Agent进程健康检查通过
  agent_instances.[N].desktop_status
    string    桌面运行状态：
    - ACTIVE：运行中
    - SHUTOFF：已关机
    - HIBERNATED：已休眠
    - ERROR：故障
  agent_instances.[N].desktop_connection
    string    桌面连接状态：
    - UNREGISTER：桌面未注册（关机后也会出现）
    - REGISTERED：桌面已注册，等待用户连接
    - CONNECTED：用户已连接，正在使用桌面
    - DISCONNECTED：桌面与客户端断开会话
  agent_instances.[N].model_config_status
    string    模型配置状态
  agent_instances.[N].channel_config_status
    string    通道配置状态：
    - UNCONFIGURED：未配置
    - APPLYING：配置中
    - CONFIGURED：已配置
    - FAILED：配置失败
  agent_instances.[N].im_channel_configs.[N]
    array<string>    IM 通道配置 ID 列表
  agent_instances.[N].create_time
    string    创建时间
  agent_instances.[N].update_time
    string    更新时间
  agent_instances.[N].product_id
    string    产品 ID
  agent_instances.[N].product_name
    string    产品名称
  agent_instances.[N].image_id
    string    镜像 ID
  agent_instances.[N].image_name
    string    镜像名称
  agent_instances.[N].desktop_pool_id
    string    桌面池 ID
  agent_instances.[N].user_name
    string    用户名
  agent_instances.[N].risks.[N].agent_id
    string    Agent 实例 ID
  agent_instances.[N].risks.[N].username
    string    用户名
  agent_instances.[N].risks.[N].create_time
    string    创建时间
  agent_instances.[N].risks.[N].type
    string    风险类型
  agent_instances.[N].agent_version
    string    Agent 版本号
  agent_instances.[N].enterprise_project_id
    string    企业项目 ID
  agent_instances.[N].security_policy_control
    integer    安全策略管控，1=开启，0=关闭
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_instances": [
    {
      "agent_status": "RUNNING",
      "ai_agent_type": "OpenClaw",
      "create_time": "2025-06-01T10:00:00Z",
      "desktop_connection": "connected",
      "desktop_id": "desktop-001",
      "desktop_status": "ACTIVE",
      "id": "1234567890",
      "im_channel_configs": [
        "feishu",
        "dingtalk-connector"
      ],
      "instance_id": "agent-instance-001",
      "instance_name": "test-agent",
      "model_config_status": "configured",
      "product_id": "product-001",
      "region_id": "cn-north-1",
      "update_time": "2025-06-02T08:30:00Z",
      "user_name": "zhangsan"
    },
    {
      "agent_status": "STOPPED",
      "ai_agent_type": "HermesAgent",
      "create_time": "2025-05-20T14:00:00Z",
      "desktop_connection": "disconnected",
      "desktop_id": "desktop-002",
      "desktop_status": "INACTIVE",
      "id": "1234567891",
      "im_channel_configs": [],
      "instance_id": "agent-instance-002",
      "instance_name": "prod-agent",
      "model_config_status": "unconfigured",
      "product_id": "product-002",
      "region_id": "cn-south-1",
      "update_time": "2025-05-21T09:15:00Z",
      "user_name": "lisi"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
