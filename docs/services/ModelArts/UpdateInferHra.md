# UpdateInferHra

本接口用于在已创建HRA策略的服务上修改指定部署的HRA策略配置，适用于需要根据业务负载或特定时间自动调整服务实例个数的场景。调用此接口前，确保服务已成功部署并获取了有效的服务ID，部署ID，并提供详细的hra策略参数，如HRA规则列表、HRA结果状态、策略状态等。修改成功后，系统将根据设定的策略自动调整服务实例个数，确保服务在指定时间内的性能和可用性。如果提供的服务ID无效、参数配置错误或系统资源不足，将返回相应的异常信息，提示用户检查输入数据的有效性或联系技术支持。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/hra`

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
  --hra_rules.[N].id
    required    string    body    规则ID，在[创建HRA策略](CreateInferHra.xml)时即可在返回体中获取，也可通过[获取推理单元配比检测信息](ShowInferHra.xml)获取当前用户拥有的HRA策略，其中id字段即为规则ID。
  --hra_rules.[N].metrics.[N].endpoint
    required    string    body    **参数解释：**
    指标采集地址，支持IP地址、域名或localhost。
    **取值范围：**
    不涉及。
  --hra_rules.[N].metrics.[N].port
    required    string    body    **参数解释：**
    指标采集端口。
    **取值范围：**
    1~65535。
  --hra_rules.[N].metrics.[N].scheme
    required    string    body    **参数解释：**
    指标采集协议。
    **取值范围：**
    - HTTP。
    - HTTPS。
  --hra_rules.[N].operate
    required    string    body    **参数解释：**
    操作类型。
    **取值范围：**
    - UPDATE：修改HRA策略规则。
    - DELETE：删除HRA策略规则。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --workspace_id
    required    string    body    **参数解释：**
    工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围：**
    不涉及。
  --disable
    optional    boolean    body    **参数解释：**
    用户控制的启用/禁用开关。
    **取值范围：**
    true表示禁用，false表示启用
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hra_rules.[N].metrics.[N].metrics_source
    optional    string    body    **参数解释：**
    指标来源类型。
    **取值范围：**
    - CONTAINER表示容器内。
    - OTHERS表示外部其他地址。
    **约束限制：**
    不涉及。
    **默认取值：**
    CONTAINER。
  --hra_rules.[N].metrics.[N].path
    optional    string    body    **参数解释：**
    指标采集路径。
    **取值范围：**
    不涉及
  --hra_rules.[N].role_replica.[N].max_replicas
    optional    integer    body    **参数解释：**
    最大副本数。
    **取值范围：**
    1~128。
  --hra_rules.[N].role_replica.[N].min_replicas
    optional    integer    body    **参数解释：**
    最小副本数。
    **取值范围：**
    1~128。
  --hra_rules.[N].role_replica.[N].name
    optional    string    body    **参数解释：**
    角色名称。
    **取值范围：**
    不涉及。
  --hra_rules.[N].scaler_type
    optional    string    body    **参数解释：**
    扩缩容类型。
    **取值范围：**
    - SIMULATOR_ALGO：模拟器算法扩缩容类型。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  --hra_rules.[N].slo_info.[N].predict_window_seconds
    optional    integer    body    **参数解释：**
    预测时间窗口。
    **约束限制：**
    60~600。
    **取值范围：**
    不涉及。
    **默认取值：**
    60。
  --hra_rules.[N].slo_info.[N].slo_objectives.[N].metric_tpot
    optional    integer    body    **参数解释：**
    TPOT指标，单位毫秒。
    **取值范围：**
    0~1000。
    **约束限制：**
    不涉及。
    **默认取值：**
    50。
  --hra_rules.[N].slo_info.[N].slo_objectives.[N].metric_ttft
    optional    integer    body    **参数解释：**
    TTFT指标，单位毫秒。
    **取值范围：**
    0~10000。
    **约束限制：**
    不涉及。
    **默认取值：**
    100。
  --hra_rules.[N].slo_info.[N].slo_objectives.[N].percental
    optional    integer    body    **参数解释：**
    SLO满足百分比。
    **取值范围：**
    0~100。
  --max_replicas
    optional    integer    body    **参数解释：**
    最大副本数。
    **取值范围：**
    1~128（由于当前版本不会进行实质扩缩，因此该配置值无效）。
    **约束限制：**
    不涉及。
    **默认取值：**
    128。
  --min_replicas
    optional    integer    body    **参数解释：**
    最小副本数。
    **取值范围：**
    1~128（由于当前版本不会进行实质扩缩，因此该配置值无效）。
    **约束限制：**
    不涉及。
    **默认取值：**
    1。
  --scale_window
    optional    integer    body    **参数解释：**
    扩缩容时间窗。
    **取值范围：**
    不涉及。
    **约束限制：**
    不涉及。
    **默认取值：**
    300（由于当前版本不会进行实质扩缩，因此该配置值无效）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts UpdateInferHra --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateInferHra --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "disable": true,
    "hra_rules": [
      {
        "id": "8e767bd5-ca5d-4e2f-af33-f944f15f1602",
        "metrics": [
          {
            "endpoint": "string",
            "metrics_source": "string",
            "path": "string",
            "port": "string",
            "scheme": "string"
          }
        ],
        "operate": "ADD",
        "role_replica": [
          {
            "max_replicas": 0,
            "min_replicas": 0,
            "name": "string"
          }
        ],
        "scaler_type": "CRON_HPA",
        "slo_info": [
          {
            "predict_window_seconds": 0,
            "slo_objectives": [
              {
                "metric_tpot": 0,
                "metric_ttft": 0,
                "percental": 0
              }
            ]
          }
        ]
      }
    ],
    "max_replicas": 0,
    "min_replicas": 0,
    "scale_window": 0,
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
hcloud ModelArts UpdateInferHra --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    hra策略ID。
    **取值范围：**
    不涉及。
  workspace_id
    string    **参数解释：**
    工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围：**
    不涉及。
  hra_rules.[N].id
    string    **参数解释：**
    规则ID，在创建HRA策略时即可在返回体中获取，也可通过查询推理单元配比检测信息获取当前用户拥有的HRA策略，其中id字段即为规则ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    规则ID。
    **默认取值：**
    不涉及。
  hra_rules.[N].name
    string    **参数解释：**
    规则名称。
    **取值范围：**
    不涉及。
  hra_rules.[N].disable
    boolean    **参数解释：**
    规则是否禁用。
    **取值范围：**
    - true：禁用。
    - false：不禁用。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  hra_rules.[N].scaler_type
    string    **参数解释：**
    扩缩容类型。
    **取值范围：**
    - SIMULATOR_ALGO：模拟器算法扩缩容类型。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  hra_rules.[N].rule_status
    string    **参数解释：**
    HRA规则状态。
    **取值范围：**
    - CREATING：创建。
    - CONFIG_SUCCESS：配置HRA策略成功。
    - EXECUTE_SUCCESS：执行HRA策略成功。
    - DELETED：删除。
    - FAILED：失败。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  hra_rules.[N].slo_info.[N].slo_objectives.[N].metric_ttft
    integer    **参数解释：**
    TTFT指标，单位毫秒。
    **取值范围：**
    0~10000。
    **约束限制：**
    不涉及。
    **默认取值：**
    100。
  hra_rules.[N].slo_info.[N].slo_objectives.[N].metric_tpot
    integer    **参数解释：**
    TPOT指标，单位毫秒。
    **取值范围：**
    0~1000。
    **约束限制：**
    不涉及。
    **默认取值：**
    50。
  hra_rules.[N].slo_info.[N].slo_objectives.[N].percental
    integer    **参数解释：**
    SLO满足百分比。
    **取值范围：**
    0~100。
  hra_rules.[N].slo_info.[N].predict_window_seconds
    integer    **参数解释：**
    预测时间窗口。
    **约束限制：**
    60~600。
    **取值范围：**
    不涉及。
    **默认取值：**
    60。
  hra_rules.[N].metrics.[N].endpoint
    string    **参数解释：**
    指标采集地址，支持IP地址、域名或localhost。
    **取值范围：**
    不涉及。
  hra_rules.[N].metrics.[N].path
    string    **参数解释：**
    指标采集路径。
    **取值范围：**
    不涉及
  hra_rules.[N].metrics.[N].port
    string    **参数解释：**
    指标采集端口。
    **取值范围：**
    1~65535。
  hra_rules.[N].metrics.[N].scheme
    string    **参数解释：**
    指标采集协议。
    **取值范围：**
    - HTTP。
    - HTTPS。
  hra_rules.[N].metrics.[N].metrics_source
    string    **参数解释：**
    指标来源类型。
    **取值范围：**
    - CONTAINER表示容器内。
    - OTHERS表示外部其他地址。
    **约束限制：**
    不涉及。
    **默认取值：**
    CONTAINER。
  hra_rules.[N].role_replica.[N].name
    string    **参数解释：**
    角色名称。
    **取值范围：**
    不涉及。
  hra_rules.[N].role_replica.[N].max_replicas
    integer    **参数解释：**
    最大副本数。
    **取值范围：**
    1~128。
  hra_rules.[N].role_replica.[N].min_replicas
    integer    **参数解释：**
    最小副本数。
    **取值范围：**
    1~128。
  disable
    boolean    **参数解释：**
    用户控制的启用/禁用开关。
    **取值范围：**
    true表示禁用，false表示启用
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  policy_status
    string    **参数解释：**
    策略状态。
    **取值范围：**
    - CREATING 创建。
    - ACTIVE 可用。
    - INACTIVE 不可用。
    - DELETED 已删除。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
  min_replicas
    integer    **参数解释：**
    最小副本数，由于当前版本不会进行实质扩缩，因此该配置值无效。
    **取值范围：**
    1~128。
  max_replicas
    integer    **参数解释：**
    最大副本数，由于当前版本不会进行实质扩缩，因此该配置值无效。
    **取值范围：**
    1~128。
  scale_window
    integer    **参数解释：**
    扩缩容时间窗，由于当前版本不会进行实质扩缩，因此该配置值无效。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disable": false,
  "hra_rules": [
    {
      "disable": false,
      "id": "d4b07447-69e1-42e5-ab8f-e22f848972d6",
      "metrics": [
        {
          "endpoint": "localhost",
          "metrics_source": "CONTAINER",
          "path": "/metrics",
          "port": "9800",
          "scheme": "http"
        }
      ],
      "name": "rule-nhqd",
      "role_replica": [
        {
          "max_replicas": 3,
          "min_replicas": 1,
          "name": "prefill"
        },
        {
          "max_replicas": 3,
          "min_replicas": 1,
          "name": "decode"
        }
      ],
      "rule_status": "CREATING",
      "scaler_type": "SIMULATOR_ALGO",
      "slo_info": [
        {
          "predict_window_seconds": 60,
          "slo_objectives": [
            {
              "metric_tpot": 50,
              "metric_ttft": 100,
              "percental": 90
            }
          ]
        }
      ]
    }
  ],
  "id": "c5a82cef-57e2-4661-a75c-644a5e7a6ef2",
  "max_replicas": 128,
  "min_replicas": 1,
  "policy_status": "ACTIVE",
  "scale_window": 0,
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
