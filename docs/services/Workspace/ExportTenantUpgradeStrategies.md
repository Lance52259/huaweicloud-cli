# ExportTenantUpgradeStrategies

异步导出升级策略数据。
- 支持按策略名称、策略类型、是否强制升级、启用状态条件筛选
- 返回导出任务ID，通过任务ID查询导出结果

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/upgrade-strategies/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ExportTenantUpgradeStrategies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ExportTenantUpgradeStrategies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ExportTenantUpgradeStrategies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
