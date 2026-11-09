# ShowV2EndpointResourceLimit

查询指定资源池各规格的端点配置限制。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/endpoint-limit`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --compute_id
    required    string    query    **参数解释**：计算资源ID，可通过[查询计算资源列表](ListV2Computes.xml)获取计算资源ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1-36个英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --engine_type
    required    string    query    **参数解释**：端点引擎类型。
    **约束限制**：不涉及。
    **取值范围**：
      - AuraJob：AuraJob引擎。
      - SparkSql：SparkSql引擎。
      - SparkJob：SparkJob引擎。
      - FlinkJob：FlinkJob引擎。
      - AuraJobV2作业管理：AuraJobV2引擎。
      - RayJob：RayJob引擎。
      - RayCluster：RayCluster引擎。
      - RayService：RayService引擎。
    **默认取值**：不涉及。
  --id
    optional    string    query    **参数解释**：端点ID，可通过[查询端点列表](ListV2Endpoints.xml)获取端点ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowV2EndpointResourceLimit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowV2EndpointResourceLimit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_id": "value",
    "engine_type": "value",
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowV2EndpointResourceLimit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].type
    string    **参数解释**：资源类型。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
  [N].spec_code
    string    **参数解释**：资源规格编码，标识资源池中具体的资源规格，由系统生成，例如"aidatalake.cpu.x86.general.1c2g"。
    **取值范围**：由英文字母、数字、小数点和中划线组成，长度为1~64个字符。
  [N].compute_allocatable
    string    **参数解释**：可分配资源汇总。
  [N].compute_allocatable.cpu
    integer    **参数解释**：cpu剩余量，单位毫核。
    **取值范围**：小于等于资源池该规格cpu大小。
  [N].compute_allocatable.mem
    integer    **参数解释**：内存剩余量，单位MB。
    **取值范围**：小于等于资源池该规格内存大小。
  [N].compute_allocatable.accelerator
    integer    **参数解释**：显卡剩余量，单位卡。
    **取值范围**：小于等于资源池该规格显卡大小。
  [N].compute_size
    string    **参数解释**：资源总量信息。
  [N].compute_size.cpu
    integer    **参数解释**：cpu总量，单位毫核。
    **取值范围**：等于资源池该规格cpu大小。
  [N].compute_size.mem
    integer    **参数解释**：内存总量，单位MB。
    **取值范围**：等于资源池该规格内存大小。
  [N].compute_size.accelerator
    integer    **参数解释**：显卡总量，单位卡。
    **取值范围**：等于资源池该规格显卡数量大小。
  [N].worker_sizes.[N].cpu
    integer    **参数解释**：可选资源配置项中的cpu大小，即单个worker的cpu配置大小，单位毫核。
    **取值范围**：小于等于资源池该规格cpu大小。
  [N].worker_sizes.[N].mem
    integer    **参数解释**：可选资源配置项中的内存大小，即单个worker的内存配置大小，单位MB。
    **取值范围**：小于等于资源池该规格内存大小。
  [N].worker_sizes.[N].accelerator
    integer    **参数解释**：可选资源配置项中的显卡数量，即单个worker的显卡配置数量，单位卡。
    **取值范围**：小于等于资源池该规格显卡大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "string"
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
