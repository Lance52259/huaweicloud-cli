# CreateNetwork

创建网络资源接口用于在系统中创建新的网络资源。该接口适用于以下场景：当需要为业务扩展、资源规划或网络架构调整时，用户可通过此接口创建新的网络资源，如虚拟网络、子网或路由等。使用该接口的前提条件是用户具有管理员权限，并且系统中具备足够的资源支持新网络资源的创建。创建操作完成后，新的网络资源将被成功添加到系统中，并可用于后续的业务配置。若用户无权限、资源不足或输入参数有误，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/networks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --apiVersion
    required    string    body    **参数解释**：API版本。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - v1
    **默认取值**：不涉及。
  --kind
    required    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：可选值如下：
    - Network：网络
    **默认取值**：不涉及。
  --metadata.labels.os.modelarts/name
    required    string    body    **参数解释**：资源池的显示名称。
    **取值范围**：只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为4-32。
  --spec.cidr
    required    string    body    **参数解释**：网络的cidr值。
    **取值范围**：
    - 172.16.0.0/12~24
    - 192.168.0.0/16~24
  --metadata.labels.os.modelarts/workspace.id
    optional    string    body    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)
    **取值范围**：不涉及。
  --spec.connection.peerConnectionList.[N].defaultGateWay
    optional    boolean    body    **参数解释**：创建默认路由的开关，默认为false不创建。
    **取值范围**：不涉及。
  --spec.connection.peerConnectionList.[N].peerSubnetId
    optional    string    body    **参数解释**：对端的子网ID。
    **取值范围**：不涉及。
  --spec.connection.peerConnectionList.[N].peerVpcId
    optional    string    body    **参数解释**：对端的VPC ID。
    **取值范围**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "apiVersion": "v1",
    "kind": "Network",
    "metadata": {
      "labels": {
        "os": {
          "modelarts/name": "",
          "modelarts/workspace": {
            "id": "string"
          }
        }
      }
    },
    "spec": {
      "cidr": "192.168.20.0/24",
      "connection": {
        "peerConnectionList": [
          {
            "defaultGateWay": true,
            "peerSubnetId": "string",
            "peerVpcId": "string"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：资源的API版本。
    **取值范围**：可选值如下：
    - v1：当前资源版本为v1。
  kind
    string    **参数解释**：资源的类型。
    **取值范围**：可选值如下：
    - Network：网络。
  metadata.name
    string    **参数解释**：网络资源的ID。
    **取值范围**：不涉及。
  metadata.creationTimestamp
    string    **参数解释**：网络的创建时间。例如"2025-11-01T03:49:41Z"。
    **取值范围**：不涉及。
  metadata.deletionTimestamp
    string    **参数解释**：网络的删除时间。例如"2025-12-01T03:49:41Z"。
    **取值范围**：不涉及。
  metadata.labels.os.modelarts/name
    string    **参数解释**：资源池的显示名称。
    **取值范围**：只能以小写字母开头，数字、中划线组成，不能以中划线结尾，且长度为4-32。
  metadata.labels.os.modelarts/workspace.id
    string    **参数解释**：工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)
    **取值范围**：不涉及。
  metadata.annotations.os.modelarts/description
    string    **参数解释**：网络的描述信息。
    **取值范围**：不能包含字符!<>=&"'。
  spec.cidr
    string    **参数解释**：网络的cidr值。
    **取值范围**：
    - 172.16.0.0/12~24
    - 192.168.0.0/16~24
  spec.connection.peerConnectionList.[N].peerVpcId
    string    **参数解释**：对端的VPC ID。
    **取值范围**：不涉及。
  spec.connection.peerConnectionList.[N].peerSubnetId
    string    **参数解释**：对端的子网ID。
    **取值范围**：不涉及。
  spec.connection.peerConnectionList.[N].defaultGateWay
    boolean    **参数解释**：创建默认路由的开关，默认为false不创建。
    **取值范围**：不涉及。
  status.phase
    string    **参数解释**：网络资源的当前状态。
    **取值范围**：可选值如下：
    - Creating：网络创建中。
    - Active：网络正常。
    - Abnormal：网络异常。
  status.connectionStatus.peerConnectionStatus.[N].peerVpcId
    string    **参数解释**：对端的VPC ID。
    **取值范围**：不涉及。
  status.connectionStatus.peerConnectionStatus.[N].peerSubnetId
    string    **参数解释**：对端的子网ID。
    **取值范围**：不涉及。
  status.connectionStatus.peerConnectionStatus.[N].defaultGateWay
    boolean    **参数解释**：创建默认路由的开关。
    **取值范围**：默认为false不创建。
  status.connectionStatus.peerConnectionStatus.[N].phase
    string    **参数解释**：网络的连接状态。
    **取值范围**：可选值如下：
    - Connecting：网络连接中
    - Active：网络连接正常
    - Abnormal：网络连接不正常
  status.connectionStatus.sfsTurboStatus.[N].name
    string    **参数解释**：sfsTurbo实例的名称。
    **取值范围**：不涉及。
  status.connectionStatus.sfsTurboStatus.[N].sfsId
    string    **参数解释**：sfsTurbo实例的ID。
    **取值范围**：不涉及。
  status.connectionStatus.sfsTurboStatus.[N].connectionType
    string    **参数解释**：关联方式。
    **取值范围**：可选值如下：
    - VpcPort：通过挂载网卡直通
    - Peering：通过对等连接打通
  status.connectionStatus.sfsTurboStatus.[N].ipAddr
    string    **参数解释**：SFS Turbo的访问地址。
    **取值范围**：不涉及。
  status.connectionStatus.sfsTurboStatus.[N].status
    string    **参数解释**：与SFS Turbo的连接状态信息。
    **取值范围**：可选值如下：
    - Active：SFS连通状态正常
    - Abnormal：SFS连通状态异常
    - Creating：SFS连通状态创建关联中
    - Deleting：SFS连通状态解除关联中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v1",
  "kind": "Network",
  "metadata": {
    "annotations": {},
    "creationTimestamp": "2022-09-16T09:44:59Z",
    "labels": {
      "os.modelarts/name": "network-7a03",
      "os.modelarts/workspace.id": "0"
    },
    "name": "network-7a03-86c13962597848eeb29c5861153a391f"
  },
  "spec": {
    "cidr": "192.168.128.0/17",
    "connection": {}
  },
  "status": {
    "phase": ""
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
