# ListTenantUpgradeStrategies

分页查询升级策略列表。
- 支持按策略名称（模糊/精确）、策略类型、是否强制升级、启用状态、优先级条件查询
- 默认按优先级升序排序

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-strategies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_accurate_name
    optional    boolean    query    是否精确匹配名称
  --is_force_upgrade
    optional    integer    query    是否强制升级：0-否 1-是
  --limit
    optional    integer    query    每页数量，默认10，最大100
  --offset
    optional    integer    query    偏移量，默认0
  --status
    optional    integer    query    启用状态：0-禁用 1-启用
  --strategy_name
    optional    string    query    策略名称（支持模糊查询）
  --strategy_priority
    optional    integer    query    协议策略优先级
  --strategy_type
    optional    integer    query    策略类型：0-服务端 1-客户端
```

## 请求示例

1. 执行 `hcloud Workspace ListTenantUpgradeStrategies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListTenantUpgradeStrategies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_accurate_name": true,
    "is_force_upgrade": 1,
    "limit": 1,
    "offset": 1,
    "status": 1,
    "strategy_name": "value",
    "strategy_priority": 1,
    "strategy_type": 1
  }
}
```

```bash
hcloud Workspace ListTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数量
  strategies.[N].id
    string    策略ID
  strategies.[N].project_id
    string    项目ID
  strategies.[N].strategy_type
    integer    策略类型：0-服务端 1-客户端
  strategies.[N].strategy_name
    string    策略名称
  strategies.[N].is_force_upgrade
    integer    是否强制升级：0-否 1-是
  strategies.[N].min_version
    string    低于此版本升级
  strategies.[N].target_version
    string    升级目标版本
  strategies.[N].strategy_desc
    string    策略描述
  strategies.[N].strategy_priority
    integer    优先级（数值越小优先级越高）
  strategies.[N].status
    integer    状态：0-禁用 1-启用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "strategies": [
    {
      "id": "strategy-001",
      "is_force_upgrade": 1,
      "min_version": "1.0.0",
      "project_id": "project-001",
      "status": 1,
      "strategy_desc": "升级到最新版本",
      "strategy_name": "vgpu 策略",
      "strategy_priority": 1,
      "strategy_type": 0,
      "target_version": "2.0.0"
    }
  ],
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
