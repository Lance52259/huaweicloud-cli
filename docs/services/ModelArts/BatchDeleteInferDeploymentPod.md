# BatchDeleteInferDeploymentPod

本接口用于批量删除同个实例下指定的多个Pod，适用于需要清理或释放不再使用的Pod资源的场景。调用此接口前，确保已具备相应的删除权限，并提供有效的Pod ID列表。删除成功后，指定的Pod将被彻底移除，不再对任何服务请求生效。如果提供的Pod ID无效、Pod已删除或权限不足，将返回相应的异常信息，提示用户检查输入数据的有效性和权限。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/{{id}}/deployments/{{deployment_name}}/instances/{{instance_name}}/pods/batch-delete`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_name
    required    string    path    **参数解释：**
    部署名称，在创建部署时即可在返回体中获取，也可通过查询服务部署列表获取当前用户拥有的部署，其name字段即为部署名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --id
    required    string    path    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --instance_name
    required    string    path    **参数解释：**
    服务实例名字，可以为all，为all时去查询所有的服务实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务实例名字。
    **默认取值：**
    不涉及。
  --pod_ids.[N]
    required    array<string>    body    **参数解释：**
    批量删除的pod ID列表。
    **约束限制：**
    0 < id个数 <= 50。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts BatchDeleteInferDeploymentPod --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts BatchDeleteInferDeploymentPod --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "pod_ids": [
      {}
    ]
  },
  "path": {
    "deployment_name": "value",
    "id": "value",
    "instance_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts BatchDeleteInferDeploymentPod --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    删除的Pod总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 50]。
    **默认取值：**
    不涉及。
  success_count
    integer    **参数解释：**
    删除成功的Pod数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [0, 50]。
    **默认取值：**
    不涉及。
  failure_count
    integer    **参数解释：**
    删除失败的Pod数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [0, 50]。
    **默认取值：**
    不涉及。
  success_items.[N].pod_id
    string    **参数解释：**
    删除成功的pod ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  failure_items.[N].pod_id
    string    **参数解释：**
    删除失败的pod ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  failure_items.[N].error_code
    string    **参数解释：**
    错误码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  failure_items.[N].error_msg
    string    **参数解释：**
    错误信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure_count": 0,
  "failure_items": [],
  "success_count": 2,
  "success_items": [
    {
      "pod_id": "dc07b311-68c6-42a3-93e4-e2277a22f9b3"
    },
    {
      "pod_id": "b20cb724-7ac0-4e99-b32f-6a43f0e59887"
    }
  ],
  "total": 2
}
```
### 成功响应示例（HTTP 207）

```json
{
  "failure_count": 2,
  "failure_items": [
    {
      "error_code": "ModelArts.8240",
      "error_msg": "删除pod失败，原因：pod已被删除",
      "pod_id": "354566e3-4e50-4d14-8682-3c0354788c17"
    },
    {
      "error_code": "ModelArts.8240",
      "error_msg": "删除pod失败，原因：pod不存在",
      "pod_id": "100bfe1a-59f9-4d52-b6ac-de5ee00ac2201"
    }
  ],
  "success_count": 1,
  "success_items": [
    {
      "pod_id": "dc07b311-68c6-42a3-93e4-e2277a22f9b3"
    }
  ],
  "total": 3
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
