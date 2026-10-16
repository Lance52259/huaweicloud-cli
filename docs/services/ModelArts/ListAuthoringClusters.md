# ListAuthoringClusters

查询用户所有Notebook资源池实例详情接口用于获取用户关联的所有Notebook资源池实例的详细信息。该接口适用于以下场景：当用户创建Notebook示例需要选择资源池时，可通过此接口获取所有资源池实例列表信息。使用该接口的前提条件是用户已注册并登录系统，且具有查看资源池实例的权限。调用成功后，接口将返回包含所有资源池实例的详细信息列表，包括实例名称、状态、节点规格等。若用户未登录、无权限访问或系统内部出现错误，接口将返回相应的错误信息，如未认证、无权限或服务不可用等。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/authoring/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释**：资源池类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - MANAGED： 公共池。
    - DEDICATED：专属池。
    
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：每一页显示实例的数量。
    **约束限制**：不涉及。
    **取值范围**：大于等于0。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：数据条目偏移量。
    **约束限制**：不涉及。
    **取值范围**：大于等于0。
    **默认取值**：0。
  --scope
    optional    string    query    **参数解释**：作业类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - NOTEBOOK：开发环境
    - TRAIN：训练作业
    - INFER：推理作业
    
    **默认取值**：NOTEBOOK。
  --workspace_id
    optional    string    query    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)
    **约束限制**：存在并使用的工作空间。
    **取值范围**：不涉及。
    **默认取值**：“0”。
```

## 请求示例

1. 执行 `hcloud ModelArts ListAuthoringClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListAuthoringClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "scope": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListAuthoringClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：正整数。
  data.[N].logic_cluster_id
    string    **参数解释**： 逻辑资源池ID。
    **取值范围**： 不涉及。
  data.[N].status
    string    **参数解释**：资源池状态。
    **取值范围**：枚举类型，取值如下：
    - PENDING：等待中。
    - INITIALIZING：初始化中。
    - INITIALIZE_FAILED：初始化失败。
    - ACTIVE：可用。
    - DELETING：删除中。
    - DELETED：已删除。
    - DELETE_FAILED：删除失败。
    - MIGRATING：迁移中。
  data.[N].pool_id
    string    **参数解释**：资源池ID。
    **取值范围**：不涉及。
  data.[N].type
    string    **参数解释**：资源池类型。
     **取值范围**：枚举类型，取值如下：
    - MANAGED：公共池。
    - DEDICATED：专属池。
  data.[N].resource_categories
    string    **参数解释**：资源类别。
    **取值范围**：枚举类型，取值如下：
    - GPU
    - CPU
    - ASCEND
  data.[N].workspace_id
    string    **参数解释**：工作空间ID。获取方法请参见[[查询工作空间列表](ListWorkspace.xml)](tag:hc,hk)。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围**：不涉及。
  data.[N].create_at
    string    **参数解释**：实例创建的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].update_at
    string    **参数解释**：实例最后更新的时间，UTC毫秒。
    **取值范围**：不涉及。
  data.[N].project_id
    string    **参数解释**：用户项目ID，获取方法请参见[获取项目ID和名称](modelarts_03_0147.xml)。
    **取值范围**：不涉及。
  data.[N].domain_id
    string    **参数解释**：账号ID。
    **取值范围**：不涉及。
  data.[N].flavors.[N].arch
    string    **参数解释**：硬件架构类型。
    **取值范围**：枚举类型，取值如下：
    - x86_64：X86架构。
    - aarch64：ARM架构。
  data.[N].flavors.[N].billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  data.[N].flavors.[N].billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  data.[N].flavors.[N].category
    string    **参数解释**：处理器类型。
    **取值范围**：枚举类型，取值如下：
    - CPU
    - GPU
    - ASCEND
  data.[N].flavors.[N].description
    string    **参数解释**：规格描述信息。
    **取值范围**：不涉及。
  data.[N].flavors.[N].evs_max_size
    string    **参数解释**：规格包含EVS时，EVS存储创建的最大上限(单位：GB)。
    **取值范围**：不涉及。
  data.[N].flavors.[N].evs_sku_code
    string    **参数解释**：规格包含EVS时，EVS存储的sku编码。
    **取值范围**：不涉及。
  data.[N].flavors.[N].feature
    string    **参数解释**：规格类别。
    **取值范围**：枚举类型，取值如下：
    - DEFAULT：CodeLab规格。
    - NOTEBOOK：Notebook规格。
  data.[N].flavors.[N].free
    boolean    **参数解释**：是否为免费规格。
    **取值范围**：布尔类型：
    - true：免费规格。
    - false：非免费规格。
  data.[N].flavors.[N].grow_support_type
    string    **参数解释**：支持站点类型。
    **取值范围**：枚举类型，取值如下：
    - COMMON：国内与国际站都支持。
    - NATIONAL：仅在国内站支持。
    - INTERNATIONAL：仅在国际站支持。
    - NONE：国内与国际站都不支持。
  data.[N].flavors.[N].id
    string    **参数解释**：规格ID。
    **取值范围**：不涉及。
  data.[N].flavors.[N].memory
    string    **参数解释**：内存大小。
    **取值范围**：不涉及。
  data.[N].flavors.[N].name
    string    **参数解释**：规格名称。
    **取值范围**：不涉及。
  data.[N].flavors.[N].sold_out
    boolean    **参数解释**：是否告罄。
    **取值范围**：布尔类型：
    - true：告罄。
    - false：未告罄。
  data.[N].flavors.[N].storages.[N]
    array<string>    **参数解释**：规格支持的存储类型。
    **取值范围**：枚举类型，取值如下：
    - EVS：云硬盘。
    - OBS：对象存储服务。
    - OBSFS：并行文件系统。
    - EFS：弹性文件服务（SFS Turbo）
  data.[N].flavors.[N].vcpus
    integer    **参数解释**：CPU核数。
    **取值范围**：不涉及。
  data.[N].flavors.[N].gpu.type
    string    **参数解释**：GPU类型。
    **取值范围**：不涉及。
  data.[N].flavors.[N].gpu.gpu
    number    **参数解释**：GPU卡数。
    **取值范围**：不涉及。
  data.[N].flavors.[N].gpu.gpu_memory
    string    **参数解释**：GPU内存。
    **取值范围**：不涉及。
  data.[N].flavors.[N].ascend.npu
    integer    **参数解释**：NPU数量。
    **取值范围**：不涉及。
  data.[N].flavors.[N].ascend.npu_memory
    string    **参数解释**：NPU内存。
    **取值范围**：不涉及。
  data.[N].flavors.[N].ascend.type
    string    **参数解释**：NPU类型。
    **取值范围**：不涉及。
  data.[N].flavors.[N].ascend.chip
    integer    **参数解释**：NPU设备数。
    **取值范围**：不涉及。
  data.[N].flavors.[N].support_eni
    boolean    **参数解释**：是否支持ENI挂载。
  data.[N].is_allow_root
    boolean    **参数解释**：资源池是否允许实例以root启动。
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：正整数。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：正整数。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "create_at": 1737690370131,
      "domain_id": "06024304b180d5090fbac00141b6cae0",
      "flavors": [
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.2u",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "Intel CPU通用规格，用于快速数据探索和实验",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "INTERNATIONAL",
          "id": "modelarts.vm.cpu.2u",
          "memory": 8388608,
          "name": "CPU: 2核 8GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 2
        },
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.4u",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "Intel CPU通用规格，用于快速数据探索和实验",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "COMMON",
          "id": "modelarts.vm.cpu.4u",
          "memory": 16777216,
          "name": "CPU: 4核 16GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 4
        },
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.8u.2xlarge.predefined",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "Intel CPU算力增强型，适用于密集计算场景下运算",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "NONE",
          "id": "modelarts.vm.cpu.8u.2xlarge.predefined",
          "memory": 33554432,
          "name": "CPU: 8核 32GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 8
        }
      ],
      "logic_cluster_id": "e393b479-bd29-4131-9d89-e8f5d98ea16c",
      "pool_id": "pool-traintest-memarts-06024304be00d5092fbdc0013d201342",
      "project_id": "06024304be00d5092fbdc0013d201342",
      "resource_categories": [
        "CPU"
      ],
      "status": "ACTIVE",
      "type": "DEDICATED",
      "update_at": 1752722684027,
      "workspace_id": "0"
    }
  ],
  "pages": 1,
  "size": 200,
  "total": 40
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
