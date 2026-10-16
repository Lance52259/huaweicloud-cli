# ListFederations

查询工作空间下的Ray联邦端点列表。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/ray-federations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：联邦端点名称，模糊查询。
    **取值范围**：长度为1~63个字符。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
```

## 请求示例

1. 执行 `hcloud AIDataLake ListFederations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListFederations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud AIDataLake ListFederations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ray_federations
    array    **参数解释**：Ray联邦端点列表。
  ray_federations.create_time
    string    -
  ray_federations.creator
    string    **参数解释**：资源所有者信息。
  ray_federations.creator.domain_id
    string    **参数解释**：账号ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  ray_federations.creator.domain_name
    string    **参数解释**：账户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  ray_federations.creator.user_id
    string    **参数解释**：用户ID。
    **约束限制**：不涉及。
    **取值范围**：长度为[1,36]的数字、英文字符和中划线(-)的组合。
    **默认取值**：不涉及。
  ray_federations.creator.user_name
    string    **参数解释**：用户名称。
    **约束限制**：不涉及。
    **取值范围**：长度为[0,64]个字符。
    **默认取值**：不涉及。
  ray_federations.description
    string    **参数解释**：Ray联邦端点描述。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~1024个字符。
  ray_federations.display_name
    string    **参数解释**：Ray联邦端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  ray_federations.error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  ray_federations.error.error_code
    string    **参数解释**：错误码。
    **取值范围**：长度为8~36个字符。
  ray_federations.error.error_msg
    string    **参数解释**：错误描述。
    **取值范围**：长度为2~4096个字符。
  ray_federations.error.solution_msg
    string    **参数解释**：解决方案描述。
    **取值范围**：长度为2~4096个字符。
  ray_federations.id
    string    **参数解释**：Ray联邦端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  ray_federations.name
    string    **参数解释**：Ray联邦端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_federations.ray_cluster_list
    array    **参数解释**：RayCluster端点信息列表。
  ray_federations.ray_cluster_list.id
    string    **参数解释**：RayCluster端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  ray_federations.ray_cluster_list.name
    string    **参数解释**：RayCluster端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_federations.ray_cluster_list.status
    string    **参数解释**：RayCluster端点状态。
    **取值范围**：
      - CREATING：创建中。
      - RUNNING：运行中。
      - CREATE_FAILED：创建失败。
      - DELETING：删除中。
      - DELETED：已删除。
      - UPDATING：更新中。
      - UPDATE_FAILED：更新失败。
      - DELETE_FAILED：删除失败。
      - FROZEN：冻结。
      - INACTIVE：未激活。
      - ON_DEMAND_FROZEN：按需冻结。
      - ABNORMAL：异常。
  ray_federations.status
    string    **参数解释**：Ray联邦端点状态。
    **取值范围**：
      - RUNNING：运行中。
      - LIMITED_AVAILABLE：部分端点可用。
      - FAULT：故障。
      - WAITING：等待中。
  ray_federations.update_time
    string    -
  total
    integer    **参数解释**：Ray联邦端点总记录数。
    **取值范围**：大于等于0的整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ray_federations": [
    {
      "create_time": "2023-05-30T12:24:30.401Z",
      "creator": {
        "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
        "domain_name": "string",
        "user_id": "0b5633ba2b904511ad514346f4d23d4b",
        "user_name": "string"
      },
      "description": "Production federation for high-concurrency workloads",
      "display_name": "联邦端点-生产01",
      "error": {
        "error_code": "lakeformation.00010003",
        "error_msg": "failed",
        "solution_msg": "Please use correct instance id."
      },
      "id": "4e3a73ad-30a0-4379-a997-78e9a8112aa7",
      "name": "federation-prod-01",
      "ray_cluster_list": [
        {
          "id": "4e3a73ad-30a0-4379-a997-78e9a8112aa7",
          "name": "ray-cluster-01",
          "status": "RUNNING"
        }
      ],
      "status": "RUNNING",
      "update_time": "2023-05-30T12:24:30.401Z"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
