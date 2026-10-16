# ListHyperCluster

查询Hyper Cluster详情列表接口用于获取所有Hyper Cluster的详细信息。该接口适用于以下场景：当用户需要了解系统中所有超节点网络的配置和状态时，可以通过此接口获取相关信息。使用该接口的前提条件是用户已登录并具有查询Hyper Cluster详情的权限。查询操作完成后，接口将返回所有超节点网络的详细信息，包括ID、名称、子网信息等。若用户无权限操作或系统中没有Hyper Cluster，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/hyper-clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    **参数解释**：Hyper Cluster的类型。
    **约束限制**：可选。
    **取值范围**：
    - HPS：默认值，查询HPS机型的Hyper Cluster。
    - ECS：查询ECS机型的Hyper Cluster。
    
    **默认取值**：HPS。
```

## 请求示例

```bash
hcloud ModelArts ListHyperCluster --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hyper_clusters.[N].id
    string    **参数解释**：hyper cluster的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  hyper_clusters.[N].name
    string    **参数解释**：hyper cluster的名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  hyper_clusters.[N].network_info.[N].hyper_cluster_subnet_id
    string    **参数解释**：hyper cluster的子网名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  hyper_clusters.[N].network_info.[N].is_default
    boolean    **参数解释**：是否默认。
    **约束限制**：不涉及。
    **取值范围**：
    - true：默认网络
    - false：非默认网络
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "hyper_clusters": [
    {
      "id": "e05f463f-b8d0-4377-bb48-a72c67432590",
      "name": "kat3ned-8-752t.80xlarge.8.matrix-6e35",
      "network_info": [
        {
          "hyper_cluster_subnet_id": "a7f3607c-4d7d-4bd0-b922-5a8f1e3a4f48",
          "is_default": true
        }
      ]
    },
    {
      "id": "c9292bec-40eb-4cac-94ea-d7ce0b7941a5",
      "name": "test-kat3ne-8.48xlarge.8.800t.matrix",
      "network_info": [
        {
          "hyper_cluster_subnet_id": "730a875a-2f98-4d4f-b93e-11ae072173d7",
          "is_default": true
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
