# CreateHyperCluster

创建Hyper Cluster接口用于在系统中创建一个新的Hyper Cluster。该接口适用于以下场景：当用户需要使用超节点网络时，可以通过此接口创建Hyper Cluster。使用该接口的前提条件是用户已登录并具有创建Hyper Cluster的权限，且系统中已配置了必要的资源。创建操作完成后，将生成一个新的超节点网络，并返回超节点网络的详细信息，包括ID、名称、子网信息等。若用户无权限操作、系统中缺少必要的资源或配置参数无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/dev-servers/hyper-clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释**：hyper cluster的名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  --hyper_cluster_subnet_id
    optional    string    body    **参数解释**：hyper cluster的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  --type
    optional    string    body    **参数解释**：服务器类型。
    **约束限制**：不涉及。
    **取值范围**：
    - HPS：超节点服务
    - ECS：弹性云服务
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts CreateHyperCluster --cli-profile=profileName --project_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：hyper cluster的ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  name
    string    **参数解释**：hyper cluster的名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  network_info.[N].hyper_cluster_subnet_id
    string    **参数解释**：hyper cluster的子网名称。
    **取值范围**：^[-_.a-zA-Z0-9]{1,64}$。
  network_info.[N].is_default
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
  "id": "74437437-6810-43b8-ba20-8f8e5bc034da",
  "name": "test-hps--1107",
  "network_info": [
    {
      "hyper_cluster_subnet_id": "47be1c96-b00c-4cc9-83cb-089893a632b6",
      "is_default": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
