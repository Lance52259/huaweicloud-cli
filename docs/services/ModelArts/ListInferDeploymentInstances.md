# ListInferDeploymentInstances

本接口用于查询当前[租户](tag:hws,hws_hk,fcs,fcs_super)[资源空间](tag:hcs,hcs_sm)的服务部署实例列表，并支持根据服务部署实例的状态进行筛选，包括运行中和已删除状态，同时支持分页和关键词筛选。适用于需要管理和监控服务实例状态的场景。调用此接口前，确保已具备相应的查询权限，并提供可选的筛选条件和分页参数。返回的列表将包含每个服务部署实例的基本信息，如部署名字、最新更新时间、状态等。如果当前租户没有符合条件的服务实例或提供的参数无效，将返回空列表或相应的异常信息，提示用户检查输入数据的有效性和权限。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{id}}/deployments/{{name}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释：**
    服务唯一id
  --name
    required    string    path    **参数解释：**
    服务部署名字，可以为all
  --instance_name
    optional    string    query    **参数解释：**
    服务实例名字。
    **取值范围：**
    不涉及。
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
  --status
    optional    array<string>    query    **参数解释：**
    服务实例状态，一次支持多种状态筛选，多种状态以","连接，不能存在空格。默认不过滤。取值范围有4种RUNNING（运行中）、ERROR（错误）、INIT（初始化）、DELETED（已删除)。
    **约束限制：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts ListInferDeploymentInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeploymentInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "id": "value",
    "name": "value",
    "project_id": "value"
  },
  "query": {
    "instance_name": "value",
    "limit": 1,
    "offset": "value",
    "status": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts ListInferDeploymentInstances --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].instance_name
    string    **参数解释：**
    服务实例名字。
    **取值范围：**
    不涉及。
  data.[N].status
    string    **参数解释：**
    服务实例状态。
    **取值范围：**
    - RUNNING：运行中
    - PENDING：未就绪
    - CONCERNING：告警
    - FAILED：失败
    - UNKNOWN：未知
    - DELETED：已删除
  data.[N].weight
    integer    **参数解释：**
    服务实例权重。
    **取值范围：**
    [0, 100] 或者为空。
  data.[N].pod_count
    integer    **参数解释：**
    服务实例pod数量。
    **取值范围：**
    不涉及。
  data.[N].running_pod_count
    integer    **参数解释：**
    服务实例运行中pod数量。
    **取值范围：**
    不涉及。
  data.[N].update_at
    integer    **参数解释：**
    服务实例最近更新时间。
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
  "current": 1,
  "data": [
    {
      "instance_name": "infer-a07f5c03-18c5-4dfb-849a-c3506020a1f8-1ghsj",
      "pod_count": 1,
      "running_pod_count": 1,
      "status": "DELETED",
      "update_at": 1747766464765,
      "weight": 50
    },
    {
      "instance_name": "infer-a07f5c03-18c5-4dfb-849a-c3506020a1f8-ecfip",
      "pod_count": 1,
      "running_pod_count": 1,
      "status": "DELETED",
      "update_at": 1747785331567,
      "weight": 50
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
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
