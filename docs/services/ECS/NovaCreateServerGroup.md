# NovaCreateServerGroup

创建弹性云服务器组。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-server-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_group.name
    required    string    body    弹性云服务器组名称，长度大于0小于256字节。
  --server_group.policies.[N]
    required    array<string>    body    与云服务器组关联的策略名称列表。包括：
    
    - anti-affinity：此组中的弹性云服务器必须安排到不同的主机。
    
    - affinity：此组中的弹性云服务器必须安排在同一主机上。
    
    - soft-anti-affinity：如果可能，应将此组中的云服务器尽量安排到不同的主机上，但如果无法实现，则仍应安排它们，而不是导致生成失败。
    
    - soft-affinity：如果可能，应将此组中的弹性云服务器尽量安排在同一主机上， 但如果无法实现，则仍应安排它们，而不是导致生成失败。 
    
    > 说明：
    
    - 当前仅支持反亲和性anti-affinity策略。
```

## 请求示例

1. 执行 `hcloud ECS NovaCreateServerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateServerGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "server_group": {
      "name": "value",
      "policies": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS NovaCreateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_group.id
    string    云服务器组UUID。
  server_group.name
    string    云服务器组名称。
  server_group.members.[N]
    array<string>    云服务器组中包含的云服务器列表。
  server_group.metadata.{*}
    string    云服务器组元数据。
  server_group.policies.[N]
    array<string>    与服务器组关联的策略名称列表。当前有效的策略名称为:
    
    anti-affinity -此组中的服务器必须安排到不同的主机；
    
    affinity -此组中的服务器必须安排在同一主机上.
    
    soft-anti-affinity –如果可能, 应将此组中的服务器安排到不同的主机, 但如果无法实现, 则仍应安排它们, 而不是导致生成失败。
    
    soft-affinity -如果可能, 应将此组中的服务器安排在同一主机上, 但如果无法实现, 则仍应安排它们, 而不是导致生成失败。
  server_group.project_id
    string    弹性云服务器组所属项目ID，UUID格式。 
    
    > 说明：
    
    - 微版本2.13新增参数。
  server_group.user_id
    string    弹性云服务器组所属用户ID，UUID格式。 
    
    > 说明：
    
    - 微版本2.13新增参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_group": {
    "id": "5bbcc3c4-1da2-4437-a48a-66f15b1b13f9",
    "members": [],
    "metadata": {},
    "name": "test",
    "policies": [
      "anti-affinity"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
