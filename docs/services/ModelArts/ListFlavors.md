# ListFlavors

查询Notebook支持的有效规格列表接口用于获取运行Notebook实例时可使用的规格选项。该接口适用于以下场景：用户需要了解Notebook实例支持的配置选项时，可通过此接口查询可用的规格列表。使用该接口的前提条件是用户已登录系统并具有访问目标Notebook实例的权限。调用该接口后，系统将返回Notebook实例支持的有效规格列表，包括内存、CPU等配置信息。若用户无权限访问指定实例或Notebook实例未运行，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/notebooks/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    optional    string    query    **参数解释**：规格处理器类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - CPU
    - GPU
    - [ASCEND](tag:hc,hk,fcs_super)
    
    **默认取值**：不涉及。
  --feature
    optional    string    query    **参数解释**：特性名称。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：用户显式创建的Notebook实例。
    
    **默认取值**：NOTEBOOK。
  --flavor_type
    optional    string    query    **参数解释**：资源类型
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    -ASCEND_SNT9：昇腾910芯片。
    -ASCEND_SNT9B：昇腾910B芯片。
    -ASCEND_SNT3：昇腾310芯片。
    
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
    optional    string    query    **参数解释**：排序方式。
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
  --type
    optional    string    query    **参数解释**：集群类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - MANAGED：公共集群
    - DEDICATED：专属集群
    
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "feature": "value",
    "flavor_type": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "type": "value"
  }
}
```

```bash
hcloud ModelArts ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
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
      "arch": "x86_64",
      "billing": {
        "code": "modelarts.vm.cpu.2u",
        "unit_num": 1
      },
      "category": "CPU",
      "description": "Intel CPU通用规格，用于快速数据探索和实验",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.2u",
      "memory": 8388608,
      "name": "CPU: 2核 8GB",
      "sold_out": false,
      "storages": [
        "EVS",
        "OBSFS",
        "EFS",
        "OBS"
      ],
      "vcpus": 2
    }
  ],
  "pages": 1,
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
