# ShowInferServiceCluster

该接口允许用户通过指定资源池的ID来查询纳管资源池的详细信息，包括实例ID、名称、Flavor规格、实例状态和实例可访问的URL。此功能适用于需要监控或管理云资源的用户，使用该接口前，用户需确保已拥有访问权限及正确的资源池ID。执行成功后，用户将获得所需的实例详情，可用于进一步的资源管理和配置。如果资源池ID无效或用户没有相应的访问权限，接口将返回错误信息，如404 Not Found或401 Unauthorized。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/clusters/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-User-Token
    optional    string    header    **参数解释：**
    用户Token。[通过调用IAM服务获取用户Token接口获取响应消息头中X-Subject-Token的值。](tag:hws,hws_hk)获取方法请参见[[获取IAM用户Token（使用密码）](modelarts_03_0004.xml)](tag:hws,hws_hk)[[获取Token](modelarts_03_0015.xml)](tag:hcs,hcs_sm)。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    required    string    path    **参数解释：**
    资源池ID，查询指定资源池下的服务，默认不过滤。可通过[查询资源池列表](ShowPool.xml)获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowInferServiceCluster --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    **参数解释：**
    工作空间ID。未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
    **取值范围：**
    不涉及。
  logic_cluster_id
    string    **参数解释：**
    资源池cceID。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    资源当前状态。
    **取值范围：**
    - ACTIVE ：开启。
    - PENDING ：待处理。
    - INITIALIZING ：初始化中。
    - INITIALIZE_FAILED ：初始化失败。
    - DELETED ：已删除。
    - DELETING ：删除中。
    - DELETE_FAILED ：删除失败。
    - MIGRATING : 迁移中。
  pool_id
    string    **参数解释：**
    专属资源池ID。
    **取值范围：**
    不涉及。
  type
    string    **参数解释：**
    专属池类型。
    **取值范围：**
    - MANAGED ：公共。
    - MANAGED_ROMA ：公共。
    - DEDICATED ：专属。
    - DEDICATED_ROMA ：专属。
  resource_categories.[N]
    array<string>    **参数解释：**
    资源池类型。
  project_id
    string    **参数解释：**
    [用户项目ID](tag:hws,hws_hk,fcs,fcs_super)[资源空间ID](tag:hcs,hcs_sm)。获取方法请参见[[获取项目ID和名称](modelarts_03_0147.xml)](tag:hws,hws_hk,fcs,fcs_super)[[获取资源空间ID和名称](modelarts_03_0147.xml)](tag:hcs,hcs_sm)。
    **取值范围：**
    不涉及。
  create_at
    integer    **参数解释：**
    资源池启用的时间，UTC毫秒。
    **取值范围：**
    不涉及。
  update_at
    integer    **参数解释：**
    资源池最后更新的时间，UTC毫秒。
    **取值范围：**
    不涉及。
  flavors.[N].arch
    string    **参数解释：**
    架构类型。
    **取值范围：**
    - X86_64
    - arm64
  flavors.[N].ascend.npu
    integer    **参数解释：**
    NPU数量。
    **取值范围：**
    不涉及。
  flavors.[N].ascend.npu_memory
    string    **参数解释：**
    NPU内存。
    **取值范围：**
    不涉及。
  flavors.[N].ascend.type
    string    **参数解释：**
    NPU类型。
    **取值范围：**
    不涉及。
  flavors.[N].ascend.ai_core
    string    **参数解释：**
    切分规格中的ai_core。
    **取值范围：**
    不涉及。
  flavors.[N].ascend.ai_cpu
    string    **参数解释：**
    切分规格中的ai_cpu。
    **取值范围：**
    不涉及。
  flavors.[N].ascend.type_alias
    string    **参数解释：**
    区分卡类型，如Snt9b3、Snt9b2
    **取值范围：**
    不涉及。
  flavors.[N].billing.code
    string    **参数解释：**
    计费码。
    **取值范围：**
    不涉及。
  flavors.[N].billing.unit_num
    integer    **参数解释：**
    计费单元。
    **取值范围：**
    不涉及。
  flavors.[N].category
    string    **参数解释：**
    规格处理器类型。
    **取值范围：**
    - CPU
    - GPU
    - [ASCEND](tag:hws,hws_hk,hk,fcs_super)
  flavors.[N].description
    string    **参数解释：**
    规格描述信息。
    **取值范围：**
    不涉及。
  flavors.[N].feature
    string    **参数解释：**
    规格类别。
    **取值范围：**
    - DEFAULT：CodeLab规格。
    - NOTEBOOK：Notebook规格。
  flavors.[N].free
    boolean    **参数解释：**
    是否为免费规格。
    **取值范围：**
    - true: 免费规格。
    - false: 付费规格。
  flavors.[N].gpu.gpu
    integer    **参数解释：**
    GPU卡数。
    **取值范围：**
    不涉及。
  flavors.[N].gpu.gpu_memory
    string    **参数解释：**
    GPU内存。
    **取值范围：**
    不涉及。
  flavors.[N].gpu.type
    string    **参数解释：**
    GPU类型。
    **取值范围：**
    不涉及。
  flavors.[N].id
    string    **参数解释：**
    规格ID。
    **取值范围：**
    不涉及。
  flavors.[N].memory
    integer    **参数解释：**
    内存大小。
    **取值范围：**
    不涉及。
  flavors.[N].name
    string    **参数解释：**
    规格名称。
    **取值范围：**
    不涉及。
  flavors.[N].sold_out
    boolean    **参数解释：**
    资源是否充足。
    **取值范围：**
    - true 资源不足。
    - false 资源充足。
  flavors.[N].storages.[N]
    array<string>    **参数解释：**
    规格支持的存储类型。
  flavors.[N].vcpus
    integer    **参数解释：**
    CPU核数。
    **取值范围：**
    不涉及。
  flavors.[N].evs_max_size
    string    **参数解释：**
    EVS磁盘最大容量。
    **取值范围：**
    不涉及。
  pool_type
    string    **参数解释：**
    资源池类型。
    **取值范围：**
    - LOGICAL ：逻辑池。
    - PHYSICAL ：物理池。
  physical_pool_id
    string    **参数解释：**
    物理资源池ID，逻辑子池对应的父池ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1721795441423,
  "flavors": [
    {
      "arch": "x86_64",
      "billing": {
        "unit_num": 0
      },
      "category": "CPU",
      "description": "General-purpose CPU specifications, ideal for data exploration and algorithm discovery",
      "evs_max_size": "4096",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.2u.8g",
      "memory": 8388608,
      "name": "CPU: 2vCPUs 8GB",
      "sold_out": false,
      "storages": [
        "OBS",
        "EFS_DEDICATED",
        "EVS",
        "OBSFS"
      ],
      "vcpus": 2
    },
    {
      "arch": "x86_64",
      "billing": {
        "code": "modelarts.vm.cpu.4u",
        "unit_num": 1
      },
      "category": "CPU",
      "description": "General-purpose Intel CPU specifications, ideal for data exploration and algorithm discovery.",
      "evs_max_size": "4096",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.4u",
      "memory": 16777216,
      "name": "CPU: 4vCPUs 16GB",
      "sold_out": false,
      "storages": [
        "OBS",
        "EFS_DEDICATED",
        "EVS",
        "OBSFS"
      ],
      "vcpus": 4
    },
    {
      "arch": "x86_64",
      "billing": {
        "code": "modelarts.vm.cpu.8u",
        "unit_num": 1
      },
      "category": "CPU",
      "description": "General computing-plus Intel CPU specifications, ideal for compute-intensive applications.",
      "evs_max_size": "4096",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.vm.cpu.8u",
      "memory": 33554432,
      "name": "CPU: 8vCPUs 32GB",
      "sold_out": false,
      "storages": [
        "OBS",
        "EFS_DEDICATED",
        "EVS",
        "OBSFS"
      ],
      "vcpus": 8
    }
  ],
  "logic_cluster_id": "df7ab421-4c12-4032-a344-b2e41aa1a962",
  "pool_id": "pool-id***example",
  "project_id": "06024304be00d***example",
  "resource_categories": [
    "CPU"
  ],
  "status": "ACTIVE",
  "type": "DEDICATED",
  "update_at": 1724767716067,
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
