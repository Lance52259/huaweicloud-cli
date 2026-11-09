# CreateOrUpdateScalingPolicy

新增/修改弹性伸缩策略,仅按需的服务器支持。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/scaling-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enable": true,
    "max_scaling_amount": 10,
    "scaling_policy_by_resource": {
      "cpu_usage_threshold": 85,
      "gpu_usage_threshold": 85,
      "mem_usage_threshold": 85
    },
    "scaling_policy_by_session": {
      "session_usage_threshold": 85,
      "shrink_after_session_idle_minutes": 60
    },
    "server_group_id": "1c873056-9f4d-11ec-b909-0242ac120002",
    "single_expansion_count": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateOrUpdateScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
