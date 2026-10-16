# ListInferClusterFlavors

该接口允许用户查询当前资源实例支持的可切换规格列表，适用于需要调整实例资源配置的场景。使用该接口前，用户需确保已登录并拥有查询权限。执行成功后，用户将获得一个包含各种可切换规格的详细列表，包括规格ID、名称、资源配额等信息，可用于后续的实例规格变更操作。如果用户没有相应的查询权限或资源实例ID无效，接口将返回错误信息，如401 Unauthorized或404 Not Found。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_type
    optional    string    query    **参数解释：**
    规格类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - CPU
    - GPU
    - ASCEND
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页列表查询的偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud ModelArts ListInferClusterFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释：**
    当前页码。
    **取值范围：**
    不涉及。
  data.[N].arch
    string    **参数解释：**
    架构类型。
    **取值范围：**
    - X86_64
    - arm64
  data.[N].ascend.npu
    integer    **参数解释：**
    NPU数量。
    **取值范围：**
    不涉及。
  data.[N].ascend.npu_memory
    string    **参数解释：**
    NPU内存。
    **取值范围：**
    不涉及。
  data.[N].ascend.type
    string    **参数解释：**
    NPU类型。
    **取值范围：**
    不涉及。
  data.[N].ascend.ai_core
    string    **参数解释：**
    切分规格中的ai_core。
    **取值范围：**
    不涉及。
  data.[N].ascend.ai_cpu
    string    **参数解释：**
    切分规格中的ai_cpu。
    **取值范围：**
    不涉及。
  data.[N].ascend.type_alias
    string    **参数解释：**
    区分卡类型，如Snt9b3、Snt9b2
    **取值范围：**
    不涉及。
  data.[N].billing.code
    string    **参数解释：**
    计费码。
    **取值范围：**
    不涉及。
  data.[N].billing.unit_num
    integer    **参数解释：**
    计费单元。
    **取值范围：**
    不涉及。
  data.[N].category
    string    **参数解释：**
    规格处理器类型。
    **取值范围：**
    - CPU
    - GPU
    - [ASCEND](tag:hws,hws_hk,hk,fcs_super)
  data.[N].description
    string    **参数解释：**
    规格描述信息。
    **取值范围：**
    不涉及。
  data.[N].feature
    string    **参数解释：**
    规格类别。
    **取值范围：**
    - DEFAULT：CodeLab规格。
    - NOTEBOOK：Notebook规格。
  data.[N].free
    boolean    **参数解释：**
    是否为免费规格。
    **取值范围：**
    - true: 免费规格。
    - false: 付费规格。
  data.[N].gpu.gpu
    integer    **参数解释：**
    GPU卡数。
    **取值范围：**
    不涉及。
  data.[N].gpu.gpu_memory
    string    **参数解释：**
    GPU内存。
    **取值范围：**
    不涉及。
  data.[N].gpu.type
    string    **参数解释：**
    GPU类型。
    **取值范围：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    规格ID。
    **取值范围：**
    不涉及。
  data.[N].memory
    integer    **参数解释：**
    内存大小。
    **取值范围：**
    不涉及。
  data.[N].name
    string    **参数解释：**
    规格名称。
    **取值范围：**
    不涉及。
  data.[N].sold_out
    boolean    **参数解释：**
    资源是否充足。
    **取值范围：**
    - true 资源不足。
    - false 资源充足。
  data.[N].storages.[N]
    array<string>    **参数解释：**
    规格支持的存储类型。
  data.[N].vcpus
    integer    **参数解释：**
    CPU核数。
    **取值范围：**
    不涉及。
  data.[N].evs_max_size
    string    **参数解释：**
    EVS磁盘最大容量。
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    每页数量。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "arch": "x86_64",
      "billing": {
        "unit_num": 1
      },
      "category": "CPU",
      "description": "CPU算力增强型，适用于密集计算场景下运算",
      "evs_max_size": "4096",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.8u.32g",
      "memory": 33554432,
      "name": "CPU: 8核 32GB",
      "sold_out": true,
      "storages": [
        "EFS",
        "OBS",
        "EVS",
        "OBSFS"
      ],
      "vcpus": 8
    },
    {
      "arch": "x86_64",
      "billing": {
        "unit_num": 1
      },
      "category": "CPU",
      "description": "CPU通用规格，用于快速数据探索和实验",
      "evs_max_size": "4096",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.2u.8g",
      "memory": 8388608,
      "name": "CPU: 2核 8GB",
      "sold_out": true,
      "storages": [
        "EFS",
        "OBS",
        "EVS",
        "OBSFS"
      ],
      "vcpus": 2
    }
  ],
  "pages": 1,
  "size": 8,
  "total": 8
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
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
