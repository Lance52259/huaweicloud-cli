# ShowQuotas

查询单租户在DDS服务下的资源配额，包括单节点实例配额、副本集实例配额、集群实例配额等。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/quotas`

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
hcloud DDS ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额资源类型，当前配额类型仅支持实例类型（instance）。
  quotas.resources.[N].mode
    string    实例类型：
    - 若值为“Single”，则表示单节点实例配额信息。
    - 若值为“ReplicaSet”，则表示副本集实例配额信息。
    - 若值为“Sharding”，则表示集群实例配额信息。
  quotas.resources.[N].quota
    integer    当前配额值。
  quotas.resources.[N].used
    integer    已使用的资源数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "mode": "Sharding",
        "quota": 80,
        "type": "instance",
        "used": 6
      },
      {
        "mode": "ReplicaSet",
        "quota": 80,
        "type": "instance",
        "used": 9
      },
      {
        "mode": "Single",
        "quota": 1000,
        "type": "instance",
        "used": 5
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
