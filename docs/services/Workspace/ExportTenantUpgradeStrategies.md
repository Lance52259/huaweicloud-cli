# ExportTenantUpgradeStrategies

异步导出升级策略数据。
- 支持按策略名称、策略类型、是否强制升级、启用状态条件筛选
- 返回导出任务ID，通过任务ID查询导出结果

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-strategies/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --language
    required    string    query    语言。  
    - zh_CN：中文
    - en_US：英文
  --is_force_upgrade
    optional    integer    query    是否强制升级：0-否 1-是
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

1. 执行 `hcloud Workspace ExportTenantUpgradeStrategies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportTenantUpgradeStrategies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "is_force_upgrade": 1,
    "language": "value",
    "status": 1,
    "strategy_name": "value",
    "strategy_priority": 1,
    "strategy_type": 1
  }
}
```

```bash
hcloud Workspace ExportTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "task-id-001"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
