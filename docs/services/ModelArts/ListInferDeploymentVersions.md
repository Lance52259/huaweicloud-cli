# ListInferDeploymentVersions

此接口用于获取指定服务部署的版本列表，适用于需要了解当前服务部署可用版本的场景，例如进行版本选择或确认当前版本信息。请求需包含有效的服务ID、部署ID，也可通过排序参数对列表进行排序。用户必须具有对目标服务部署的查看权限。请求成功后，返回该服务部署的所有在线版本信息，包括版本号、发布时间和状态。若服务ID/部署ID无效或用户无权限，则返回400 Bad Request或403 Forbidden；若服务部署无在线版本，则返回空列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    **参数解释：**
    部署ID，在[添加部署](CreateInferDeployment.xml)时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其中deployment_id字段即为部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    部署ID。
    **默认取值：**
    不涉及。
  --service_id
    required    string    path    **参数解释：**
    服务ID，在创建服务时即可在返回体中获取，也可通过查询服务列表接口获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    指定返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,500]
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页列表查询的偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --sort_key
    optional    string    query    **参数解释：**
    排序字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    - create_at：按创建时间排序。
    - update_at：按更新时间排序。
    **默认取值：**
    update_at。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferDeploymentVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferDeploymentVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "deployment_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_key": "value"
  }
}
```

```bash
hcloud ModelArts ListInferDeploymentVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].infer_name
    string    **参数解释：**
    部署id。
    **取值范围：**
    不涉及。
  data.[N].version
    string    **参数解释：**
    部署版本
    **取值范围：**
    不涉及。
  data.[N].version_status
    string    **参数解释：**
    版本状态
    **取值范围：**
    不涉及。
  data.[N].description
    string    **参数解释：**
    版本描述
    **取值范围：**
    不涉及。
  data.[N].create_at
    string    **参数解释：**
    创建时间
    **取值范围：**
    不涉及。
  data.[N].update_at
    string    **参数解释：**
    更新时间
    **取值范围：**
    不涉及。
  data.[N].deploy_type
    string    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  current
    integer    **参数解释：**
    当前页码，从0开始计数。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页数量。
    **取值范围：**
    不涉及。
  pages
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
      "create_at": "2025-12-01 16:37:24",
      "description": "",
      "infer_name": "a07f5c03-547c-40cc-814b-312284779ebf",
      "update_at": "2025-12-01 16:37:24",
      "version": "1.0.0",
      "version_status": "ACTIVE"
    },
    {
      "create_at": "2025-12-01 16:37:24",
      "description": "",
      "infer_name": "a07f5c03-547c-40cc-814b-312284779ebf",
      "update_at": "2025-12-01 16:37:24",
      "version": "1.0.1",
      "version_status": "INACTIVE"
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
