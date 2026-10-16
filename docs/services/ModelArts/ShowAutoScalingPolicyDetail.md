# ShowAutoScalingPolicyDetail

获取自动扩缩容策略详情。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/models/{{model_id}}/auto-scaling-policies/{{policy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --model_id
    required    string    path    模型ID。
  --policy_id
    required    string    path    自动扩缩容策略ID。
  --service_id
    required    string    path    服务ID。
```

## 请求示例

```bash
hcloud ModelArts ShowAutoScalingPolicyDetail --cli-profile=profileName --project_id=value --model_id=value --policy_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间ID，默认0，代表默认工作空间。
  policy_name
    string    自动扩缩容策略的名称
  policy_id
    string    自动扩缩容策略的ID
  policy_type
    string    自动扩缩容策略类型，参数值当前仅支持cron，表示定时扩缩容策略。
  created_at
    string    更新时间，格式为YYYY-MM-DDThh:mm:ss，UTC时间
  updated_at
    string    更新时间，格式为YYYY-MM-DDThh:mm:ss，UTC时间。
  rules.[N].rule_name
    string    自动扩缩容规则的名称。
  rules.[N].schedule
    string    在定时类型自动扩缩容策略中，任务运行的时间与周期。
  rules.[N].target_replicas
    integer    自动扩缩容的目标实例数。
  rules.[N].disable
    boolean    规则是否禁用。可选值如下：
    - true：该规则设置禁用状态。
    - false：该规则设置启用状态。
  rules.[N].status
    string    规则最新状态。可选值如下：
    - creating：规则创建中
    - creation-succeed：规则创建成功。
    - creation-failed：规则创建失败。
    - trigger-succeed：规则触发成功。
    - trigger-failed：规则触发失败。
  rules.[N].trigger_time
    string    最近一次规则触发时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2024-01-01T00:00:00Z,",
  "policy_id": "a9c8efe54f584caaa087725895a746b5",
  "policy_name": "autoscalingtest001",
  "policy_type": "cron",
  "rules": [
    {
      "disable": false,
      "rule_name": "autoscalingrule001",
      "schedule": "0 0 * * *",
      "status": "trigger-succeed",
      "target_replicas": 2,
      "trigger_time": "2024-01-02T00:00:00"
    }
  ],
  "updated_at": "2024-01-01T00:00:00Z,",
  "workspace_id": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
