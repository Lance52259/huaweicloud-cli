# ListInferDeploymentPods

本接口用于查询指定服务部署的pod列表，并支持选择是否只获取当前运行中的pod。适用于需要管理和监控服务部署pod状态的场景。调用此接口前，确保已具备相应的查询权限，并提供有效的服务ID、部署ID和可选的筛选参数pod status（如是否只获取当前运行中的pod）。返回的列表将包含每个pod的基本信息，如pod名称、pod所在node的IP、pod所在node名字、pod角色、状态、最近更新时间等。如果指定的服务ID无效或当前服务没有pod，将返回空列表或相应的异常信息，提示用户检查输入数据的有效性和权限。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{id}}/deployments/{{deployment_name}}/instances/{{name}}/pods`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_name
    required    string    path    **参数解释：**
    部署名称，在创建部署时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其name字段即为部署名称。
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
  --name
    required    string    path    **参数解释：**
    服务实例名字，可以为all，为all时去查询所有的服务实例。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务实例名字。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定每一页返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --offset
    optional    string    query    **参数解释：**
    分页列表的起始页。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --pod_id
    optional    string    query    **参数解释：**
    pod ID。
    **取值范围：**
    不涉及。
  --pod_name
    optional    string    query    **参数解释：**
    pod名字。
    **取值范围：**
    不涉及。
  --pod_node_ip
    optional    string    query    **参数解释：**
    pod节点IP地址。
    **取值范围：**
    不涉及。
  --pod_node_name
    optional    string    query    **参数解释：**
    pod节点名称。
    **取值范围：**
    不涉及。
  --pod_role_name
    optional    string    query    **参数解释：**
    pod所属单元名称。
    **取值范围：**
    不涉及。
  --status
    optional    array<string>    query    **参数解释：**
    pod状态，一次支持多种状态筛选，多种状态以","连接，不能存在空格。默认不过滤。取值范围有7种RUNNING（运行中）、PENDING（未就绪）、SUCCEEDED（成功）、FAILED（失败）、ABNORMAL（异常）、UNKNOWN（未知）、DELETED（已删除）。
    **约束限制：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListInferDeploymentPods --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeploymentPods --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "deployment_name": "value",
    "id": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value",
    "pod_id": "value",
    "pod_name": "value",
    "pod_node_ip": "value",
    "pod_node_name": "value",
    "pod_role_name": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListInferDeploymentPods --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释：**
    当前页码，从0开始计数。
    **取值范围：**
    不涉及。
  data.[N].pod_id
    string    **参数解释：**
    od ID。
    **取值范围：**
    不涉及。
  data.[N].pod_name
    string    **参数解释：**
    pod名字。
    **取值范围：**
    不涉及。
  data.[N].pod_node_ip
    string    **参数解释：**
    pod所在node的IP。
    **取值范围：**
    不涉及。
  data.[N].pod_node_name
    string    **参数解释：**
    pod所在node的名字。
    **取值范围：**
    不涉及。
  data.[N].pod_role
    string    **参数解释：**
    pod角色。
    **取值范围：**
    不涉及。
  data.[N].status
    string    **参数解释：**
    pod服务状态。
    **取值范围：**
    有7种状态。RUNNING（运行中）、PENDING（未就绪）、SUCCEEDED（成功）、FAILED（失败）、ABNORMAL（异常）、UNKNOWN（未知）、DELETED（已删除）。
  data.[N].update_time
    integer    **参数解释：**
    最近更新时间。
    **取值范围：**
    不涉及。
  data.[N].pod_role_name
    string    **参数解释：**
    pod所属单元名称。
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数，根据传入的limit字段和数据总条数计算得出。如总记录条数为10，limit（单页最大条目数）为3，则页数为4。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页数量。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录条数。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 0,
  "data": [
    {
      "pod_id": "7e92b18d-555d-4155-887b-3c7aedf267e9",
      "pod_name": "infer-e274e26d-8348-48b5-ab20-143860879899-au4bc-role-0-65xmt6s",
      "pod_node_ip": "100.**.**.**",
      "pod_node_name": "os-node-created-5l9bf",
      "pod_role": "role-0",
      "pod_role_name": "role-0",
      "status": "RUNNING"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 1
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
