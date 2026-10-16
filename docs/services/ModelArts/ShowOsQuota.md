# ShowOsQuota

查询OS配额接口用于获取ModelArts OS服务中部分资源的配额信息，如资源池配额、网络配额等。该接口适用于以下场景：当需要了解资源池或网络资源的使用限制、规划资源分配或监控资源使用情况时，用户可通过此接口获取相关配额信息。使用该接口的前提条件是ModelArts OS服务已部署且用户具有相应的权限（如管理员权限或资源管理权限）。调用接口成功后，系统将返回资源池配额、网络配额等详细信息，帮助用户更好地进行资源规划和管理。若用户无权限访问该接口、服务不可用或配额信息未配置，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowOsQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    **参数解释**：资源类型
    **取值范围**：可选值如下：
    - 	VPC：虚拟私有云。
    - 	SUBNET：子网。
    - 	SECURITY_GROUP：安全组。
    - 	SECURITY_GROUP_RULE：安全组规则。
    - 	PUBLIC_IP：公网IP。
    - 	VPC_PEER：VPC对端链接个数。
    - 	FIREWALL：防火墙。
    - 	SHARE_BANDWIDTH：共享带宽。
    - 	SHARE_BANDWIDTH_IP：共享带宽IP。
    - 	LOADBALANCER：负载均衡。
    - 	LISTENER：监听器。
    - 	PHYSICAL_CONNECT：物理连接。
    - 	VIRTUAL_INTERFACE：虚拟接口。
    - 	VPC_CONTAIN_ROUTETABLE：VPC包含的路由表。
    - 	ROUTETABLE_CONTAIN_ROUTES：路由表包含的路由。
  quotas.resources.[N].quota
    string    **参数解释**： 资源配额上限。
    **取值范围**： 不涉及。
  quotas.resources.[N].used
    string    **参数解释**： 已使用配额。
    **取值范围**： 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 15,
        "type": "pool",
        "used": 10
      },
      {
        "quota": 15,
        "type": "network",
        "used": 10
      }
    ]
  }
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
