# ListInferIntranetConnectionApplications

本接口用于查询当前所有的内网接入申请记录，适用于需要管理和监控内网接入申请状态的场景。调用此接口前，确保已具备相应的查询权限。返回的列表将包含每个内网接入申请的基本信息，如申请ID、创建时间、状态、Region ID等。如果当前租户没有内网接入申请记录，将返回空列表。如果调用时出现权限不足或其他系统异常，将返回相应的异常信息，提示用户检查权限或联系技术支持。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/intranet-connection/requests`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    optional    string    query    **参数解释：**
    内网接入ID。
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
    optional    integer    query    **参数解释：** 分页列表查询的偏移量。 **约束限制：** offset必须是limit的整数倍。 **取值范围：** 不涉及。 **默认取值：** 0。
  --pool_id
    optional    string    query    **参数解释：**
    资源池的id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --scene
    optional    string    query    **参数解释：**
    内网访问场景。
    **约束限制：**
    不涉及。
    **取值范围：**
    - POOL：用户资源池接入场景
    - VPC：用户VPC网络接入场景
    **默认取值：**
    不涉及。
  --service_id
    optional    string    query    **参数解释：**
    服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --service_name
    optional    string    query    **参数解释：**
    服务名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --sort_dir
    optional    string    query    **参数解释：**
    排序方式
    **约束限制：**
    不涉及。
    **取值范围：**
    - ASC: 递增排序。
    - DESC: 递减排序。
    **默认取值：**
    DESC。
  --sort_key
    optional    string    query    **参数解释：**
    排序字段，多个字段以","分隔，支持create_at, update_at，默认值update_at。
    **约束限制：**
    不涉及。
    **取值范围：**
    - create_at：按创建时间排序。
    - update_at：按更新时间排序。
    **默认取值：**
    update_at。
  --status
    optional    string    query    **参数解释：**
    内网接入状态，支持列表查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    - APPROVING：审批中
    - REJECTED：拒绝
    - CONNECTING：接入中
    - CONNECTED：已接入
    - CANCELED：已取消
    - FAILED：失败
    - DELETING：删除中
    **默认取值：**
    不涉及。
  --vpc_id
    optional    string    query    **参数解释：**
    VPC网络的id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --vpc_name
    optional    string    query    **参数解释：**
    VPC网络的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --workspace_id
    optional    string    query    **参数解释：**
    工作空间ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferIntranetConnectionApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferIntranetConnectionApplications --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "offset": 1,
    "pool_id": "value",
    "scene": "value",
    "service_id": "value",
    "service_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "vpc_id": "value",
    "vpc_name": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListInferIntranetConnectionApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释：**
    当前页。
    **取值范围：**
    不涉及。
  pages
    integer    **参数解释：**
    总页数。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    每页大小。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    数据总量。
    **取值范围：**
    不涉及。
  data.[N].applicant_user_name
    string    **参数解释：**
    申请方用户名。
    **取值范围：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    内网接入id。
    **取值范围：**
    不涉及。
  data.[N].message
    string    **参数解释：**
    申请描述。
    **取值范围：**
    不涉及。
  data.[N].owner_domain_name
    string    **参数解释：**
    审核方domain name。
     **取值范围：**
    不涉及。
  data.[N].scene
    string    **参数解释：**
    内网访问场景。
    **约束限制：**
    不涉及。
    **取值范围：**
    - POOL：用户资源池接入场景
    - VPC：用户VPC接入场景
    **默认取值：**
    不涉及。
  data.[N].service_id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    不涉及。
  data.[N].service_name
    string    **参数解释：**
    服务名。
    **取值范围：**
    不涉及。
  data.[N].status
    string    **参数解释：**
    内网接入状态，支持列表查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    - APPROVING：审批中
    - REJECTED：拒绝
    - CONNECTING：接入中
    - CONNECTED：已接入
    - CANCELED：已取消
    - FAILED：失败
    - DELETING：删除中
    **默认取值：**
    不涉及。
  data.[N].subnet_id
    string    **参数解释：**
    子网ID。
    **取值范围：**
    不涉及。
  data.[N].url_list.[N]
    array<string>    **参数解释：**
    访问地址列表。
  data.[N].custom_url_list.[N]
    array<string>    **参数解释：**
    访问地址列表。
  data.[N].vpc_id
    string    **参数解释：**
    VPC ID。
    **取值范围：**
    不涉及。
  data.[N].dispatcher_group_id
    string    **参数解释：**
    服务绑定的dispatcher组ID。
    **取值范围：**
    不涉及。
  data.[N].type
    string    **参数解释：**
    接入粒度：SERVICE、GLOBAL
    **取值范围：**
    不涉及。
  data.[N].maos_network_name
    string    **参数解释：**
    资源池网络名称。
    **取值范围：**
    不涉及。
  data.[N].service_type
    string    **参数解释：**
    服务类型。
    **取值范围：**
    不涉及。
  data.[N].pool_id
    string    **参数解释：**
    资源池ID。
    **取值范围：**
    不涉及。
  data.[N].create_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  data.[N].update_at
    string    **参数解释：**
    修改时间。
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
      "applicant_user_name": "user_name****example",
      "create_at": 1753156304363,
      "dispatcher_group_id": "ca29ce14-b475-4bee-93****example",
      "id": "566149dd-d0ce-43e6-9f2d-57608a36de80",
      "owner_domain_name": "domain_name****example",
      "scene": "VPC",
      "service_id": "e78773fa-4b27-446e-801d-42c****example",
      "service_name": "service-ll-722-10",
      "status": "CONNECTED",
      "subnet_id": "339e64b8-ec66-4a08-b710-c51****example",
      "type": "SERVICE",
      "update_at": 1753156315023,
      "url_list": [
        "https://100.**.**.**/v2/infer/e78773fa-4b27-446e-****example"
      ],
      "vpc_id": "15e04c58-45df-44ee-8b5c-****example"
    }
  ],
  "pages": 15,
  "size": 1,
  "total": 15
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
