# GetAuthorizations

查看授权列表接口用于查看授权信息。该接口适用于以下场景：当用户需要了解当前的授权情况、审核权限分配或管理权限时，可通过此接口查看授权列表。使用该接口的前提条件是用户具备查看授权的权限。查看操作完成后，将返回授权列表，包括被授权的资源、授权类型以及授权内容等信息。若用户无权限查看或授权列表不存在，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/authorizations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,1000]。
    **默认取值**：1000。
  --offset
    optional    integer    query    **参数解释**：分页列表的起始页。
    **约束限制**：不涉及。
    **取值范围**：非负整数。
    **默认取值**：0。
  --order
    optional    string    query    **参数解释**：排序方式。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - ASC：递增排序。
    - DESC：递减排序。
    **默认取值**：ASC。
  --sort_by
    optional    string    query    **参数解释**：指定排序字段。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - user_name：IAM用户名称。
    - create_time：创建时间。
    **默认取值**：user_name。
```

## 请求示例

1. 执行 `hcloud ModelArts GetAuthorizations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts GetAuthorizations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_by": "value"
  }
}
```

```bash
hcloud ModelArts GetAuthorizations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    number    **参数解释**：授权信息总数。
    **取值范围**：不涉及。
  auth.[N]
    array<string>    **参数解释**：授权信息列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth": [
    {
      "content": "modelarts_agency",
      "create_time": 15657747821288,
      "type": "agency",
      "user_id": "****d80fb058844ae8b82aa66d9fe****",
      "user_name": "iam-user01"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
