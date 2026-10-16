# ShowSwitchableFlavors

查询Notebook支持的可切换规格列表接口用于获取创建Notebook实例时可选择的规格选项。该接口适用于以下场景：用户需要了解Notebook实例支持的配置选项时，可通过此接口查询可用的规格列表。使用该接口的前提条件是用户已登录系统并具有创建Notebook实例的权限。调用该接口后，系统将返回Notebook实例支持的可切换规格列表，包括内存、CPU等配置信息。若用户无权限创建Notebook实例，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notebooks/{{id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：Notebook实例ID。ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID），可通过调用[[查询Notebook实例列表接口](https://support.huaweicloud.com/api-modelarts/ListNotebooks.html#section0)](tag:hc)[[查询Notebook实例列表接口](https://support.huaweicloud.com/intl/zh-cn/api-modelarts/ListNotebooks.html#section0)](tag:hk)获取。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：每一页显示的有效规格数量，默认不限制。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：分页记录的起始位置偏移量。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：0。
  --sort_dir
    optional    string    query    **参数解释**：实例排序方式。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - ASC：升序
    - DESC：降序
    
    **默认取值**：DESC。
  --sort_key
    optional    string    query    **参数解释**：排序的字段，多个字段使用(“,”)逗号分隔。
    **约束限制**：不涉及。
    **取值范围**：长度限制为128个字符，支持大小写字母、数字、中划线、下划线和逗号。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowSwitchableFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowSwitchableFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud ModelArts ShowSwitchableFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].arch
    string    **参数解释**：架构类型。
    **取值范围**：枚举类型，取值如下：
    - x86_64
    - aarch64
  data.[N].ascend.npu
    integer    **参数解释**：NPU数量。
    **取值范围**：不涉及。
  data.[N].ascend.npu_memory
    string    **参数解释**：NPU内存。
    **取值范围**：不涉及。
  data.[N].ascend.type
    string    **参数解释**：NPU类型。
    **取值范围**：不涉及。
  data.[N].ascend.chip
    integer    **参数解释**：NPU设备数。
    **取值范围**：不涉及。
  data.[N].billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  data.[N].billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  data.[N].category
    string    **参数解释**：规格处理器类型。
    **取值范围**：枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  data.[N].description
    string    **参数解释**：规格描述信息。
    **取值范围**：不涉及。
  data.[N].feature
    string    **参数解释**：实例类别。
    **取值范围**：枚举类型，取值如下：
    - DEFAULT：CodeLab免费规格实例，每个用户最多只能创建一个。
    - NOTEBOOK：计费规格实例。
  data.[N].free
    boolean    **参数解释**：是否为免费规格。
    **取值范围**：布尔类型：
    - true：免费规格。
    - false：不是免费规格。
  data.[N].gpu.gpu
    integer    **参数解释**：GPU卡数。
    **取值范围**：不涉及。
  data.[N].gpu.gpu_memory
    string    **参数解释**：GPU内存。
    **取值范围**：不涉及。
  data.[N].gpu.type
    string    **参数解释**：GPU类型。
    **取值范围**：不涉及。
  data.[N].id
    string    **参数解释**：规格ID。
    **取值范围**：不涉及。
  data.[N].memory
    integer    **参数解释**：内存大小。
    **取值范围**：不涉及。
  data.[N].name
    string    **参数解释**：规格名称。
    **取值范围**：不涉及。
  data.[N].sold_out
    boolean    **参数解释**：资源是否充足。
    **取值范围**：布尔类型：
    - true 资源不足
    - false 资源充足
  data.[N].storages.[N]
    array<string>    **参数解释**：规格支持的存储类型。枚举类型，取值如下：
    - EFS
    - EVS
  data.[N].vcpus
    integer    **参数解释**：CPU核数。
    **取值范围**：不涉及。
  data.[N].evs_max_size
    string    **参数解释**：规格包含EVS时，EVS存储创建的最大上限(单位：GB)。
    **取值范围**：不涉及。
  data.[N].evs_sku_code
    string    **参数解释**：规格包含EVS时，EVS存储的sku编码。
    **取值范围**：不涉及。
  data.[N].grow_support_type
    string    **参数解释**：支持站点类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：国内与国际站都支持。
    - NATIONAL：仅在国内站支持。
    - INTERNATIONAL：仅在国际站支持。
    - NONE：国内与国际站都不支持。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
  flavors.[N].arch
    string    **参数解释**：架构类型。
    **取值范围**：枚举类型，取值如下：
    - x86_64
    - aarch64
  flavors.[N].ascend.npu
    integer    **参数解释**：NPU数量。
    **取值范围**：不涉及。
  flavors.[N].ascend.npu_memory
    string    **参数解释**：NPU内存。
    **取值范围**：不涉及。
  flavors.[N].ascend.type
    string    **参数解释**：NPU类型。
    **取值范围**：不涉及。
  flavors.[N].ascend.chip
    integer    **参数解释**：NPU设备数。
    **取值范围**：不涉及。
  flavors.[N].billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  flavors.[N].billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  flavors.[N].category
    string    **参数解释**：规格处理器类型。
    **取值范围**：枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
  flavors.[N].description
    string    **参数解释**：规格描述信息。
    **取值范围**：不涉及。
  flavors.[N].feature
    string    **参数解释**：实例类别。
    **取值范围**：枚举类型，取值如下：
    - DEFAULT：CodeLab免费规格实例，每个用户最多只能创建一个。
    - NOTEBOOK：计费规格实例。
  flavors.[N].free
    boolean    **参数解释**：是否为免费规格。
    **取值范围**：布尔类型：
    - true：免费规格。
    - false：不是免费规格。
  flavors.[N].gpu.gpu
    integer    **参数解释**：GPU卡数。
    **取值范围**：不涉及。
  flavors.[N].gpu.gpu_memory
    string    **参数解释**：GPU内存。
    **取值范围**：不涉及。
  flavors.[N].gpu.type
    string    **参数解释**：GPU类型。
    **取值范围**：不涉及。
  flavors.[N].id
    string    **参数解释**：规格ID。
    **取值范围**：不涉及。
  flavors.[N].memory
    integer    **参数解释**：内存大小。
    **取值范围**：不涉及。
  flavors.[N].name
    string    **参数解释**：规格名称。
    **取值范围**：不涉及。
  flavors.[N].sold_out
    boolean    **参数解释**：资源是否充足。
    **取值范围**：布尔类型：
    - true 资源不足
    - false 资源充足
  flavors.[N].storages.[N]
    array<string>    **参数解释**：规格支持的存储类型。枚举类型，取值如下：
    - EFS
    - EVS
  flavors.[N].vcpus
    integer    **参数解释**：CPU核数。
    **取值范围**：不涉及。
  flavors.[N].evs_max_size
    string    **参数解释**：规格包含EVS时，EVS存储创建的最大上限(单位：GB)。
    **取值范围**：不涉及。
  flavors.[N].evs_sku_code
    string    **参数解释**：规格包含EVS时，EVS存储的sku编码。
    **取值范围**：不涉及。
  flavors.[N].grow_support_type
    string    **参数解释**：支持站点类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：国内与国际站都支持。
    - NATIONAL：仅在国内站支持。
    - INTERNATIONAL：仅在国际站支持。
    - NONE：国内与国际站都不支持。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 2,
        "npu_memory": "32",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.xlarge",
        "unit_num": 2
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.2",
      "memory": 201326592,
      "name": "Ascend: 2*Ascend snt9|CPU: 48vCPUs 192GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 48
    },
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 8,
        "npu_memory": "128",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.8xlarge",
        "unit_num": 1
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.8",
      "memory": 805306368,
      "name": "Ascend: 8*Ascend snt9|CPU: 192vCPUs 768GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 192
    }
  ],
  "flavors": [
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 2,
        "npu_memory": "32",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.xlarge",
        "unit_num": 2
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.2",
      "memory": 201326592,
      "name": "Ascend: 2*Ascend snt9|CPU: 48vCPUs 192GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 48
    },
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 8,
        "npu_memory": "128",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.8xlarge",
        "unit_num": 1
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.8",
      "memory": 805306368,
      "name": "Ascend: 8*Ascend snt9|CPU: 192vCPUs 768GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 192
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
