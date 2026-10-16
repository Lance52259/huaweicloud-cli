# ShowTrainingJobFlavors

获取训练作业支持的公共规格。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-job-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_type
    optional    string    query    查询训练作业规格的类型，不填为查询所有。枚举值：
     - CPU
     - GPU
     - [Ascend](tag:hc,hk,fcs_super)
```

## 请求示例

```bash
hcloud ModelArts ShowTrainingJobFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    训练作业资源规格总数。
  flavors.[N].pool_id
    string    **参数解释**：训练作业选择的资源池ID。
    **取值范围**：不涉及。
  flavors.[N].flavor_id
    string    资源规格的ID。
  flavors.[N].flavor_name
    string    资源规格的名称。
  flavors.[N].support_engines
    string    **参数解释**：该规格支持的训练引擎列表（JSON 数组字符串格式）。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  flavors.[N].support_groups
    string    **参数解释**：该规格支持的用户组列表。若为空则默认为 `public`。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：`public`
  flavors.[N].max_num
    integer    资源规格的最大节点数。
  flavors.[N].flavor_type
    string    资源规格的类型。可选值如下：
    - CPU
    - GPU
    - [Ascend](tag:hc,hk,fcs_super)
  flavors.[N].billing.code
    string    **参数解释**：计费码。
    **取值范围**：不涉及。
  flavors.[N].billing.unit_num
    integer    **参数解释**：计费单元。
    **取值范围**：不涉及。
  flavors.[N].flavor_info.max_num
    integer    可以选择的最大节点数量（max_num，为1代表不支持分布式）。
  flavors.[N].flavor_info.cpu.arch
    string    cpu架构。
  flavors.[N].flavor_info.cpu.core_num
    integer    核数。
  flavors.[N].flavor_info.gpu.unit_num
    integer    gpu卡数。
  flavors.[N].flavor_info.gpu.product_name
    string    产品名。
  flavors.[N].flavor_info.gpu.memory
    string    内存。
  flavors.[N].flavor_info.npu.unit_num
    string    npu卡数。
  flavors.[N].flavor_info.npu.product_name
    string    产品名。
  flavors.[N].flavor_info.npu.memory
    string    内存。
  flavors.[N].flavor_info.memory.size
    integer    内存大小。
  flavors.[N].flavor_info.memory.unit
    string    内存单元数。
  flavors.[N].flavor_info.disk.size
    integer    磁盘大小。
  flavors.[N].flavor_info.disk.unit
    string    磁盘大小单位。
  flavors.[N].attributes.{*}
    string    其他规格属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "billing": {
        "code": "modelarts.vm.cpu.2u",
        "unit_num": 1
      },
      "flavor_id": "modelarts.vm.cpu.2u",
      "flavor_info": {
        "cpu": {
          "arch": "x86",
          "core_num": 2
        },
        "disk": {
          "size": 50,
          "unit": "GB"
        },
        "max_num": 1,
        "memory": {
          "size": 8,
          "unit": "GB"
        }
      },
      "flavor_name": "Computing CPU(2U) instance",
      "flavor_type": "CPU"
    },
    {
      "billing": {
        "code": "modelarts.vm.cpu.8u",
        "unit_num": 1
      },
      "flavor_id": "modelarts.vm.cpu.8u",
      "flavor_info": {
        "cpu": {
          "arch": "x86",
          "core_num": 8
        },
        "disk": {
          "size": 50,
          "unit": "GB"
        },
        "max_num": 16,
        "memory": {
          "size": 32,
          "unit": "GB"
        }
      },
      "flavor_name": "Computing CPU(8U) instance",
      "flavor_type": "CPU"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
