# NovaCreateServerGroup

创建弹性云服务器组。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-server-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateServerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateServerGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateServerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
