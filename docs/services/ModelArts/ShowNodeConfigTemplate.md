# ShowNodeConfigTemplate

查询节点配置模板接口用于获取指定节点配置模板的详细信息。该接口适用于以下场景：当用户需要查看节点配置模板的内容、管理节点配置或进行相关操作时，可通过此接口获取指定节点配置模板的详细信息。使用该接口的前提条件是节点配置模板已存在且用户具有相应的访问权限。调用该接口后，系统将返回指定节点配置模板的详细信息，包括模板名称、版本、配置参数及描述等。若节点配置模板不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/nodeconfigtemplates/{{nodeconfigtemplate_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --nodeconfigtemplate_name
    required    string    path    **参数解释**：节点配置模板的名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowNodeConfigTemplate --cli-profile=profileName --project_id=value --nodeconfigtemplate_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**： API版本。
    **取值范围**： 可选值如下：
    - v1
  kind
    string    **参数解释**： 资源类型。
    **取值范围**： 可选值如下：
    - NodeConfigTemplate：节点配置模板
  metadata.name
    string    **参数解释**： 节点配置模板的名称。
    **取值范围**： 不涉及。
  spec.dockerBaseSize
    integer    **参数解释**： 资源池节点上单容器的可用磁盘空间大小，单位G。
    **取值范围**： 不涉及。
  spec.dockerLvmConfig.dockerThinPool
    integer    **参数解释**： 资源池节点Docker盘占数据盘的百分比。例如Docker盘大小占用数据盘20%，该参数值为20。
    **取值范围**： 不涉及。
  spec.dockerLvmConfig.kubernetesLV
    integer    **参数解释**： 资源池节点上kubelet占数据盘的百分比。例如Docker盘大小占用数据盘20%，该参数值为20。
    **取值范围**： 不涉及。
  spec.dockerLvmConfig.dockerDiskType
    string    **参数解释**： 磁盘类型。
    **取值范围**： 可选值如下：
    - evs：云硬盘
    - ssd：本地SSD硬盘
  spec.dockerLvmConfig.lvType
    string    **参数解释**： LVM写入模式。
    **取值范围**： 可选值如下：
    - striped：条带模式，使用多块磁盘组成条带模式，能够提升磁盘性能
    - linear：线性模式
  spec.osList.[N].name
    string    **参数解释**：操作系统名称。
    **取值范围**：不涉及。
  spec.osList.[N].imageId
    string    **参数解释**：操作系统镜像id, 裸金属规格该字段不为空。
    **取值范围**：不涉及。
  spec.osList.[N].preferred
    boolean    **参数解释**：是否优选。
    **取值范围**：不涉及。
  spec.osList.[N].eos
    boolean    **参数解释**：操作系统是否即将停止服务, end of service。
    **取值范围**：不涉及。
  spec.osList.[N].offline
    boolean    **参数解释**：操作系统是否下线。
    **取值范围**：不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "kind": "NodeConfigTemplate",
  "metadata": {
    "name": "base.template"
  },
  "spec": {
    "dockerBaseSize": 50,
    "dockerLvmConfig": {
      "dockerDiskType": "evs",
      "dockerThinPool": 90,
      "kubernetesLV": 10
    }
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.50005101",
  "error_msg": "Nodeconfigtemplate {name} not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
