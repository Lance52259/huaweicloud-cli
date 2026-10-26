# CreateV2Compute

创建计算资源。此接口为异步接口，可通过[查询计算资源操作记录列表](ListV2ComputeVersions.xml)接口获取操作结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/computes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --capacity.[N].capacity
    required    integer    body    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~48000。
    **默认取值**：不涉及。
  --capacity.[N].spec_code
    required    string    body    **参数解释**：资源规格。
    **约束限制**：不涉及。
    **取值范围**：由英文字母、数字、小数点和中划线组成，长度为1~64个字符。
    **默认取值**：不涉及。
  --capacity.[N].type
    required    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：计算资源名称。
    **约束限制**：不涉及。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
    **默认取值**：不涉及。
  --charge_mode
    optional    string    body    **参数解释**：计费模式。
    **约束限制**：不涉及。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
    **默认取值**：postPaid。
  --description
    optional    string    body    **参数解释**：资源描述信息。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号字符。长度为0~512个字符。
    **默认取值**：不涉及。
  --prometheus_config.aom_prometheus_id
    optional    string    body    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
  --prometheus_config.enable
    optional    boolean    body    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
  --properties.{*}
    optional    string    body    **参数解释**：计算资源额外属性键值对映射。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：资源标签的键。
    **约束限制**：不涉及。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Compute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Compute --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capacity": [
      {
        "capacity": 1,
        "spec_code": "value",
        "type": "value"
      }
    ],
    "charge_mode": "value",
    "description": "value",
    "name": "value",
    "prometheus_config": {
      "aom_prometheus_id": "value",
      "enable": true
    },
    "properties": {
      "{*}": "value"
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Compute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": [
    {
      "capacity": 8,
      "resource_id": "03141229-84cd-4b1b-9733-dd124320c125",
      "spec_code": "aidatalake.cpu.x86.general.1c4g",
      "type": "CPU"
    }
  ],
  "charge_mode": "postPaid",
  "create_time": "2026-05-14T04:22:18.000+00:00",
  "creator": {
    "domain_id": "domain_id",
    "domain_name": "domain_name",
    "user_id": "user_id",
    "user_name": "user_name"
  },
  "description": "测试计算资源",
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "name": "compute-01",
  "status": "PREPARING",
  "tags": [
    {
      "key": "test",
      "value": "ai"
    }
  ],
  "update_time": "2026-05-14T04:22:18.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
