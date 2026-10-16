# ShowScalingPolicy

查询服务器组弹性伸缩策略,如果服务器未配置策略时响应默认策略。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scaling-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_group_id
    required    string    query    服务器组唯一标识。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowScalingPolicy --cli-profile=profileName --project_id=value --server_group_id=value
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
