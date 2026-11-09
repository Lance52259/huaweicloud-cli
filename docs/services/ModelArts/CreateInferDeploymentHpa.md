# CreateInferDeploymentHpa

本接口用于在已部署的服务上创建定时扩缩容策略，适用于需要根据业务负载或特定时间自动调整服务实例个数的场景。调用此接口前，确保服务已成功部署并获取了有效的服务ID，并提供详细的扩缩容策略参数，如扩缩容时间、实例个数范围、条件触发器等。创建成功后，系统将根据设定的策略自动调整服务实例个数，确保服务在指定时间内的性能和可用性。如果提供的服务ID无效、参数配置错误或系统资源不足，将返回相应的异常信息，提示用户检查输入数据的有效性或联系技术支持。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/hpa`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --hpa_rules.[N].schedule
    required    string    body    **参数解释：**
    定时自动扩缩容执行的cron表达式，不支持秒，从分钟开始设定
    **取值范围：**
    不涉及。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].target_replicas
    required    integer    body    **参数解释：**
    自动扩缩容目标实例数。
    **取值范围：**
    1-128，接口能接受浮点类型，后端会自动向下取整
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].type
    required    string    body    **参数解释：**
    自动扩缩容类型。
    **取值范围：**
    - CRON_HPA：定时扩缩容策略
    - METRIC_HPA：指标扩缩容策略
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --target_resource_id
    required    string    body    **参数解释：**
    自动扩缩容策略绑定的目标ID
    **取值范围：**
    实例组ID
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --target_resource_type
    required    string    body    **参数解释：**
    自动扩缩容策略绑定的目标类型。
    **取值范围：**
    - GROUP：实例组
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    required    string    body    **参数解释：**
    自动扩缩容类型。
    **取值范围：**
    - CRON_HPA：定时扩缩容策略
    - METRIC_HPA：指标扩缩容策略
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].disable
    optional    boolean    body    **参数解释：**
    自动扩缩容规则是否启用。
    **取值范围：**
    - false：启动
    - true：不启动
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].downscale_window
    optional    integer    body    **参数解释：**
    自动扩缩容扩容冷却时间。
    **取值范围：**
    1-128，接口能接受浮点类型，后端会自动向下取整
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].id
    optional    string    body    **参数解释：**
    自动扩缩容id
    **取值范围：**
    支持4-64个字符，可以包含字母、汉字、数字、中划线和下划线。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].max_replicas
    optional    integer    body    **参数解释：**
    自动扩缩容最大实例数。
    **取值范围：**
    1-128，接口能接受浮点类型，后端会自动向下取整
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].min_replicas
    optional    integer    body    **参数解释：**
    自动扩缩容最小实例数。
    **取值范围：**
    1-128，接口能接受浮点类型，后端会自动向下取整
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].name
    optional    string    body    **参数解释：**
    自动扩缩容规则名。
    **取值范围：**
    支持4-64个字符，可以包含小写字母、数字和中划线，必须以小写字母开头，不能以中划线结尾。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].operate
    optional    string    body    **参数解释：**
    自动扩缩容类型。
    **取值范围：**
    - ADD：添加扩缩容策略规则
    - UPDATE：修改扩缩容策略规则
    - DELETE：删除扩缩容策略规则
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].status
    optional    string    body    **参数解释：**
    自动扩缩容类型。
    **取值范围：**
    - CREATING：创建扩缩容策略
    - CONFIG_SUCCESS：配置成功扩缩容策略
    - EXECUTE_SUCCESS：执行成功扩缩容策略
    - DELETED：删除扩缩容策略
    - FAILED：失败扩缩容策略
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hpa_rules.[N].upscale_window
    optional    integer    body    **参数解释：**
    自动扩缩容缩容冷却时间。
    **取值范围：**
    1-128，接口能接受浮点类型，后端会自动向下取整
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --workspace_id
    optional    string    body    **参数解释：**
    工作空间ID。
    **取值范围：**
    - 0：默认空间ID
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateInferDeploymentHpa --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateInferDeploymentHpa --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "hpa_rules": [
      {
        "disable": false,
        "downscale_window": 0,
        "id": "8e767bd5-ca5d-4e2f-af33-f944f15f1602",
        "max_replicas": 0,
        "min_replicas": 0,
        "name": "rule_test",
        "operate": "ADD",
        "schedule": "* * * * *",
        "status": "CREATING",
        "target_replicas": 3,
        "type": "CRON_HPA",
        "upscale_window": 0
      }
    ],
    "target_resource_id": "8a927efb-c13a-47ff-a765-74e127f19d9c",
    "target_resource_type": "GROUP",
    "type": "CRON_HPA",
    "workspace_id": 0
  },
  "path": {
    "deployment_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateInferDeploymentHpa --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
      "disable": true,
      "hpa_id": "8521e55e-219f-4769-8a2f-08a78c02182e",
      "id": "accba651-d3fd-4434-8254-61d30e9e1b45",
      "name": "test-rule2",
      "schedule": "0 0 * * ?",
      "status": "CREATING",
      "target_replicas": 1,
      "type": "CRON_HPA"
    },
    {
      "disable": false,
      "hpa_id": "8521e55e-219f-4769-8a2f-08a78c02182e",
      "id": "7447626f-6c94-4ad7-a527-d3fa04706788",
      "name": "test-rule3",
      "schedule": "38 10 * * ?",
      "status": "CREATING",
      "target_replicas": 3,
      "type": "CRON_HPA"
    }
  ],
  "id": "8521e55e-219f-4769-8a2f-08a78c02182e",
  "name": "cron-hpa-8a927efb-2e23-42e5-92ea-de86b4aba750",
  "status": "ACTIVE",
  "target_resource_id": "8a927efb-2e23-42e5-92ea-de86b4aba750",
  "target_resource_type": "GROUP"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
