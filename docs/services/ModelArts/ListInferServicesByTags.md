# ListInferServicesByTags

该接口适用于需要根据标签或资源名称查找相关资源的场景，例如在资源管理和搜索中，用户可以通过指定标签或进行模糊查询来查找符合特定条件的资源。通过调用此接口，用户可以基于多个标签或资源名称进行精确或模糊查询，若不传标签则返回所有资源。用户必须具有足够的权限，且目标资源需存在。查询成功后，返回符合条件的资源列表；若失败，返回具体的错误信息。常见异常包括权限验证错误、资源不存在错误和参数验证错误。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/modelarts-service-v2/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
    offset必须是limit的整数倍。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --workspace_id
    optional    string    query    **参数解释：**
    工作空间ID，workspaceId将会被设置为null。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    body    **参数解释：**
    指定每一页返回的最大条目数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    10。
  --matches.[N].key
    optional    string    body    **参数解释：**
    匹配项名称，目前只支持resource_name。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --matches.[N].value
    optional    string    body    **参数解释：**
    匹配项的值，不区分大小写，key为resource_name时使用模糊查询，匹配资源名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --offset
    optional    integer    body    **参数解释：**
    分页列表的起始页。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签的key。
    **取值范围：**
    不涉及。
  --tags.[N].values.[N]
    optional    array<string>    body    **参数解释：**
    相同key的标签value合并后的列表。
    **取值范围：**
    不涉及。
  --without_any_tag
    optional    boolean    body    **参数解释：**
    是否只查询没有打标签的资源。
    **约束限制：**
    不涉及。
    **取值范围：**
    true：只查询没有打标签的资源。
    false：查询所有资源。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferServicesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferServicesByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "workspace_id": "value"
  }
}
```

```bash
hcloud ModelArts ListInferServicesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_detail
    object    **参数解释：**
    资源详情，用于扩展，默认为空。
    **取值范围：**
    不涉及
  resources.[N].resource_id
    string    **参数解释：**
    资源ID。
    **取值范围：**
    不涉及
  resources.[N].resource_name
    string    **参数解释：**
    资源名称。
    **取值范围：**
    不涉及
  resources.[N].tags.[N].key
    string    **参数解释：**
    标签键字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1~128，标签的键可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
    **默认取值：**
    不涉及。
  resources.[N].tags.[N].value
    string    **参数解释：**
    标签值字段。
    **约束限制：**
    字母、数字、下划线、点、斜杠、等号、加号、减号和@符号。
    **取值范围：**
    长度为0~255。
    **默认取值：**
    不涉及。
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_id": "6efce7bf-677d-400f-b451-3543ed997a24",
      "resource_name": "service-79ca",
      "tags": [
        {
          "key": "model_version",
          "value": "0.1"
        },
        {
          "key": "gpu_type",
          "value": "v100"
        }
      ]
    }
  ],
  "total_count": 1000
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
