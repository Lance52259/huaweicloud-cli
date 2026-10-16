# ListResourceFlavors

查询资源规格列表接口用于获取可用的资源规格信息。该接口适用于以下场景：当需要查看或选择资源规格以创建资源池、分配资源或了解可用资源规格时，用户可通过此接口获取资源规格的详细信息。使用该接口的前提条件是用户具有相应的权限（如管理员权限或资源管理权限）。调用接口成功后，系统将返回资源规格的列表，包括规格ID、名称、CPU核数、内存大小、存储容量等详细信息。若用户无权限访问该接口或系统中未配置资源规格，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resourceflavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --continue
    optional    string    query    **参数解释**：分页查询的偏移标志。
    **约束限制**：不涉及。
    **取值范围**：取值来自用户上一次分页查询响应结果中metadata.continue中的值，值为空默认无偏移。
    **默认取值**：不涉及。
  --labelSelector
    optional    string    query    **参数解释**：标签筛选查询。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：分页单次查询返回的资源数量。
    **约束限制**：不涉及。
    **取值范围**：0 - 500。
    **默认取值**：500。
```

## 请求示例

```bash
hcloud ModelArts ListResourceFlavors --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v1：当前资源版本为v1
  kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - ResourceFlavorList：资源规格列表
  metadata.continue
    string    **参数解释**：分页查询的偏移标志。
    **取值范围**：取值来自用户上一次分页查询响应结果中metadata.continue中的值，值为空默认无偏移。
  metadata.remainingItemCount
    integer    **参数解释**：分页查询中剩余资源的数量。
    **默认取值**：不涉及。
  items.[N].apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v1：当前资源版本为v1
  items.[N].kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - ResourceFlavor：资源规格
  items.[N].metadata.name
    string    **参数解释**：资源规格的ID。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].metadata.labels.os.modelarts/scope
    string    **参数解释**：资源规格支持作业类型，以“.”分割。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].metadata.annotations.os.modelarts.flavor/image.filter
    string    **参数解释**：资源规格支持的私有镜像的过滤条件。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  items.[N].spec.type
    string    **参数解释**：资源规格类型。
    **取值范围**：可选值如下：
    - Dedicate：物理资源规格。物理资源规格可以创建节点资源。
    [- Logical：逻辑资源规格。](tag:hcso)
  items.[N].spec.cpuArch
    string    **参数解释**：资源规格实例的计算架构。
    **取值范围**：可选值如下：
    - x86：x86架构。
    - arm64：ARM架构。
  items.[N].spec.cpu
    string    **参数解释**：资源规格实例的CPU核心数量。
    **取值范围**：不涉及。
  items.[N].spec.memory
    string    **参数解释**：资源规格实例的内存大小。以Gi为单位。
    **取值范围**：不涉及。
  items.[N].spec.gpu.type
    string    **参数解释**：卡类型。
    **取值范围**：不涉及。
  items.[N].spec.gpu.size
    string    **参数解释**：芯片数量。reseverd for backwards compatibility
    **取值范围**：不涉及。
  items.[N].spec.gpu.memory
    string    **参数解释**：单卡显存大小。
    **取值范围**：不涉及。
  items.[N].spec.gpu.card
    string    **参数解释**：卡数量。
    **取值范围**：不涉及。
  items.[N].spec.gpu.chip
    string    **参数解释**：芯片数量。值同size字段一致。
    **取值范围**：不涉及。
  items.[N].spec.npu.type
    string    **参数解释**：卡类型。
    **取值范围**：不涉及。
  items.[N].spec.npu.size
    string    **参数解释**：芯片数量。reseverd for backwards compatibility
    **取值范围**：不涉及。
  items.[N].spec.npu.memory
    string    **参数解释**：单卡显存大小。
    **取值范围**：不涉及。
  items.[N].spec.npu.card
    string    **参数解释**：卡数量。
    **取值范围**：不涉及。
  items.[N].spec.npu.chip
    string    **参数解释**：芯片数量。值同size字段一致。
    **取值范围**：不涉及。
  items.[N].spec.dataVolume.[N].volumeType
    string    **参数解释**：磁盘类型[，具体内容可参考[磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)](tag:hc)。
    **取值范围**：可选值如下：
    - SSD：超高IO硬盘
    - GPSSD：通用型SSD
    - SAS：高IO硬盘
  items.[N].spec.dataVolume.[N].size
    string    **参数解释**：磁盘大小，单位为Gi。
    **取值范围**：不涉及。
  items.[N].spec.billingModes.[N]
    array<integer>    **参数解释**：资源规格支持的计费模式。
  items.[N].spec.billingCode
    string    **参数解释**：资源规格计费码。
    **取值范围**：不涉及。
  items.[N].spec.jobFlavors.[N]
    array<string>    **参数解释**：资源规格支持的作业类型列表。
  items.[N].status.phase.{*}
    string    **参数解释**：资源规格的容量状态，格式为key/value键值对。其中，key为az编码，value为对应az资源的状态，可选值如下：
    - normal：正常。
    - soldout：售罄
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "kind": "ResourceFlavor",
      "metadata": {
        "labels": {},
        "name": "modelarts.vm.cpu8u32g"
      },
      "spec": {
        "billingCode": "modelarts.vm.cpu.8ud",
        "billingModes": [
          0
        ],
        "cpu": "8",
        "cpuArch": "x86",
        "memory": "32Gi",
        "type": "Dedicate"
      },
      "status": {
        "phase": {
          "cn-north-7a": "soldout",
          "cn-north-7b": "soldout",
          "cn-north-7c": "normal"
        }
      }
    }
  ],
  "kind": "ResourceFlavorList",
  "metadata": {}
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.50001000",
  "error_msg": "token is invalid"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Resourceflavor not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
