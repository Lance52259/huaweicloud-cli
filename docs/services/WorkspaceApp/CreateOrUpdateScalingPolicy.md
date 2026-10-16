# CreateOrUpdateScalingPolicy

新增/修改弹性伸缩策略,仅按需的服务器支持。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/scaling-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --max_scaling_amount
    required    integer    body    最大扩容数量。
  --scaling_policy_by_session.shrink_after_session_idle_minutes
    required    integer    body    给定时间内无会话连接的的实例进行释放。
  --server_group_id
    required    string    body    服务器组唯一标识(仅按需服务器组支持该操作)。
  --single_expansion_count
    required    integer    body    单次扩容数量。
  --enable
    optional    boolean    body    是否启用策略,默认启用：
    'true': 启用
    'false': 禁用
  --scaling_policy_by_resource.cpu_usage_threshold
    optional    integer    body    分组的总cpu使用率(达到阈值后扩容)。
  --scaling_policy_by_resource.gpu_usage_threshold
    optional    integer    body    分组的总显存使用率(达到该阈值后扩容)。
  --scaling_policy_by_resource.mem_usage_threshold
    optional    integer    body    分组的总mem使用率(达到该阈值后扩容)。
  --scaling_policy_by_session.session_usage_threshold
    optional    integer    body    分组的总会话使用率(达到该阈值后扩容)。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enable": true,
    "max_scaling_amount": 1,
    "scaling_policy_by_resource": {
      "cpu_usage_threshold": 1,
      "gpu_usage_threshold": 1,
      "mem_usage_threshold": 1
    },
    "scaling_policy_by_session": {
      "session_usage_threshold": 1,
      "shrink_after_session_idle_minutes": 1
    },
    "server_group_id": "value",
    "single_expansion_count": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable
    boolean    是否启用策略,默认启用：
    'true': 启用
    'false': 禁用
  max_scaling_amount
    integer    最大扩容数量。
  single_expansion_count
    integer    单次扩容数量。
  scaling_policy_by_session.session_usage_threshold
    integer    分组的总会话使用率(达到该阈值后扩容)。
  scaling_policy_by_session.shrink_after_session_idle_minutes
    integer    给定时间内无会话连接的的实例进行释放。
  scaling_policy_by_resource.cpu_usage_threshold
    integer    分组的总cpu使用率(达到阈值后扩容)。
  scaling_policy_by_resource.mem_usage_threshold
    integer    分组的总mem使用率(达到该阈值后扩容)。
  scaling_policy_by_resource.gpu_usage_threshold
    integer    分组的总显存使用率(达到该阈值后扩容)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable": true,
  "max_scaling_amount": 10,
  "scaling_policy_by_resource": {
    "cpu_usage_threshold": 85,
    "gpu_usage_threshold": 55,
    "mem_usage_threshold": 60
  },
  "scaling_policy_by_session": {
    "session_usage_threshold": 85,
    "shrink_after_session_idle_minutes": 60
  },
  "single_expansion_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
