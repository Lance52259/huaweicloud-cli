# ShowInferDeploymentHpa

本接口用于在已部署的服务上查看自动扩缩容策略。调用此接口前，确保服务已成功部署并获取了有效的服务ID。查询成功后，返回服务对应的策略信息，如规则ID，规则名称，扩缩容类型，扩缩容状态，扩缩容cron表达式，目标实例数等。如果提供的服务ID无效、参数配置错误或系统资源不足，将返回相应的异常信息，提示用户检查输入数据的有效性或联系技术支持。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/hpa`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    **参数解释：**
    部署ID，在[添加部署](CreateInferDeployment.xml)时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其中deployment_id字段即为部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    部署ID。
    **默认取值：**
    不涉及。
  --service_id
    required    string    path    **参数解释：** 服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowInferDeploymentHpa --cli-profile=profileName --project_id=value --deployment_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    自动扩缩容策略ID
    **取值范围：**
    不涉及。
  name
    string    **参数解释：**
    自动扩缩容策略名称
    **取值范围：**
    不涉及。
  target_resource_id
    string    **参数解释：**
    自动扩缩容策略绑定的目标ID
    **取值范围：**
    实例组ID
  target_resource_type
    string    **参数解释：**
    自动扩缩容策略绑定的目标类型。
    **取值范围：**
    - GROUP：实例组
  min_replicas
    integer    **参数解释：**
    自动扩缩容最小实例数。
    **取值范围：**
    1-128
  max_replicas
    integer    **参数解释：**
    自动扩缩容最大实例数。
    **取值范围：**
    1-128
  status
    string    参数解释：**
    自动扩缩容策略状态。
    **取值范围：**
    - INACTIVE：不启用
    - ACTIVE：配置成功
    - DELETED：已删除
  workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    - 0：默认空间ID
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)
  hpa_rules.[N].id
    string    **参数解释：**
    自动扩缩容规则ID
    **取值范围：**
    不涉及。
  hpa_rules.[N].hpa_id
    string    **参数解释：**
    自动扩缩容规则关联的策略ID
    **取值范围：**
    不涉及。
  hpa_rules.[N].name
    string    **参数解释：**
    自动扩缩容规则名
    **取值范围：**
    支持4-64个字符，可以包含字母、汉字、数字、中划线和下划线。
  hpa_rules.[N].type
    string    **参数解释：**
    自动扩缩容类型。
    **取值范围：**
    - CRON_HPA：定时扩缩容策略
    - METRIC_HPA：指标扩缩容策略
  hpa_rules.[N].schedule
    string    **参数解释：**
    定时自动扩缩容执行的cron表达式，不支持秒，从分钟开始设定
    **取值范围：**
    不涉及。
  hpa_rules.[N].target_replicas
    integer    **参数解释：**
    自动扩缩容目标实例数。
    **取值范围：**
    1-128
  hpa_rules.[N].disable
    string    **参数解释：**
    自动扩缩容规则是否启用。
    **取值范围：**
    - false
    - true
  hpa_rules.[N].status
    string    **参数解释：**
    自动扩缩容规则状态。
    **取值范围：**
    - CREATING：创建中
    - CONFIG_SUCCESS：配置成功
    - EXECUTE_SUCCESS：执行成功
    - DELETED：已删除
    - FAILED: 执行失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hpa_rules": [
    {
      "disable": false,
      "name": "rule_test",
      "schedule": "string",
      "status": "CREATING",
      "target_replicas": 2,
      "type": "CRON_HPA"
    },
    {
      "disable": false,
      "name": "rule_test1",
      "schedule": "string",
      "status": "CONFIG_SUCCESS",
      "target_replicas": 2,
      "type": "CRON_HPA"
    }
  ],
  "id": "85b6562d-df8b-4fec-a646-a6c8fe348185",
  "max_replicas": 10,
  "min_replicas": 1,
  "name": "hpa_test",
  "status": "ACTIVE",
  "target_resource_id": null,
  "target_resource_type": null,
  "type": null,
  "workspace_id": 0
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
