# CreateRoceNetwork

创建RoCE网络接口用于在系统中创建一个新的RoCE网络。该接口适用于以下场景：当用户需要为高性能计算或低延迟应用创建专用的RoCE网络时，可以通过此接口创建并配置RoCE网络。使用该接口的前提条件是用户已登录并具有创建RoCE网络的权限，且系统中已配置了必要的网络资源。创建操作完成后，将生成一个新的RoCE网络，并返回网络的详细信息，包括网络ID、子网信息、配置参数等。若用户无权限操作、系统中缺少必要的网络资源或网络配置参数无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/networks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --network_type
    optional    string    body    **参数解释**：RoCE网络类型。
    **约束限制**：不涉及。
    **取值范围**：
     - vxlan_roce
     - roce_v2
    
    **默认取值**：不涉及。
  --physical_network
    optional    string    body    **参数解释**：物理网络名称。
    **约束限制**：^[-_.a-zA-Z0-9]{1,64}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts CreateRoceNetwork --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  network.id
    string    **参数解释**：RoCE网络id。
    **取值范围**：不涉及。
  network.name
    string    **参数解释**：RoCE网络名称。
    **取值范围**：不涉及。
  network.project_id
    string    **参数解释**：项目ID。
    **取值范围**：不涉及。
  network.status
    string    **参数解释**：状态。
    **参数解释**：不涉及。
  network.tenant_id
    string    **参数解释**：租户id。
    **取值范围**：不涉及。
  network.subnets
    string    **参数解释**：子网。
    **取值范围**：不涉及。
  network.provider:network_type
    string    **参数解释**：RoCE网络类型。
    **取值范围**：不涉及。
  network.provider:physical_network
    string    **参数解释**：实际物理网络。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "network": {
    "id": "11111cfe-7234-4105-8307-0f7eb8a0244c",
    "name": "lite server_roce_pod101_0b15",
    "project_id": "11111583c880d2362fd1c012d7bb14bf",
    "provider:network_type": "vxlan_roce",
    "provider:physical_network": "roce_pod101",
    "status": "ACTIVE",
    "subnets": "[\"11111d19-8a52-417e-9fef-aa88e68ac4a5\"]",
    "tenant_id": "11111583c880d2362fd1c012d7bb14bf"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
