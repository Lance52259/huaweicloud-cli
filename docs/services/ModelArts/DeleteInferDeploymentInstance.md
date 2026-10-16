# DeleteInferDeploymentInstance

本接口用于删除指定的单个部署的实例，适用于需要清理或释放不再使用的部署实例资源的场景。调用此接口前，确保已具备相应的删除权限，并提供有效的服务实例ID、部署ID。删除成功后，指定的服务部署实例将被彻底移除，不再对任何请求生效。如果提供的服务实例ID、部署ID无效、服务实例已删除或权限不足，将返回相应的异常信息，提示用户检查输入数据的有效性和权限。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/services/{{id}}/deployments/{{deployment_name}}/instances/{{name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_name
    required    string    path    **参数解释：**
    部署名称。
  --id
    required    string    path    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --name
    required    string    path    **参数解释：**
    服务实例名字，可以为all，为all时去查询所有的服务实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务实例名字。
    **默认取值：**
    不涉及。
  --force
    optional    boolean    query    **参数解释：**
    是否强制删除。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：强制删除。
    - false：不强制删除。
    **默认取值：**
    false。
  --operation
    optional    string    query    **参数解释：**
    删除操作类型。
    **约束限制：**
    枚举值。
    **取值范围：**
    - DELETE：直接删除，释放资源。
    - RECREATE：删除后重建。
    **默认取值：**
    RECREATE。
```

## 请求示例

1. 执行 `hcloud ModelArts DeleteInferDeploymentInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts DeleteInferDeploymentInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "deployment_name": "value",
    "id": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "force": true,
    "operation": "value"
  }
}
```

```bash
hcloud ModelArts DeleteInferDeploymentInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_name
    string    **参数解释：**
    服务实例名字。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_name": "infer-689e24bb-3cf7-48c3-9ab5-67c0ade4dba7-fp74f"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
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
