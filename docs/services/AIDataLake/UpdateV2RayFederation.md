# UpdateV2RayFederation

更新Ray联邦端点。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`PUT /v2/workspaces/{{workspace_id}}/ray-federations/{{ray_federation_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ray_federation_id
    required    string    path    **参数解释**：可通过[查询Ray联邦端点列表](ListV2RayFederations.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：Ray联邦端点描述。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~1024个字符。
    **默认取值**：不涉及。
  --display_name
    optional    string    body    **参数解释**：Ray联邦端点显示名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
    **默认取值**：不涉及。
  --name
    optional    string    body    **参数解释**：Ray联邦端点名称。
    **约束限制**：不能修改。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
    **默认取值**：不涉及。
  --ray_cluster_list.[N].id
    optional    string    body    **参数解释**：RayCluster端点ID，可通过[查询Ray联邦端点列表](ListV2RayFederations.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake UpdateV2RayFederation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake UpdateV2RayFederation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "value",
    "display_name": "value",
    "name": "value",
    "ray_cluster_list": [
      {
        "id": "value"
      }
    ]
  },
  "path": {
    "ray_federation_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake UpdateV2RayFederation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    -
  creator
    string    **参数解释**：资源所有者信息。
  creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  description
    string    **参数解释**：Ray联邦端点描述。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号。字符长度为0~1024个字符。
  display_name
    string    **参数解释**：Ray联邦端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  id
    string    **参数解释**：Ray联邦端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  name
    string    **参数解释**：Ray联邦端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_cluster_list
    array    **参数解释**：RayCluster 端点信息列表。
  ray_cluster_list.id
    string    **参数解释**：RayCluster端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  ray_cluster_list.name
    string    **参数解释**：RayCluster端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_cluster_list.status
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
  status
    string    **参数解释**：Ray联邦端点状态。
    **取值范围**：
      - RUNNING：运行中。
      - LIMITED_AVAILABLE：部分端点可用。
      - FAULT：故障。
      - WAITING：等待中。
  update_time
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "description": "string",
  "display_name": "string",
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "string",
  "name": "string",
  "ray_cluster_list": [
    {
      "id": "string",
      "name": "string",
      "status": "CREATING"
    }
  ],
  "status": "RUNNING",
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
