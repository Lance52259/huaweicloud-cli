# ListPolicyTemplate

查询策略模板概要信息列表，包含策略信息以及应用对象信息。用户在创建策略组的时候，可以根据已有策略模板按需调整配置，快速完成策略组的创建。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/policy-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询的数量，值区间[1-100]。
  --offset
    optional    integer    query    查询的偏移量。
  --policy_group_name
    optional    string    query    根据策略模板名字过滤结果。
```

## 请求示例

```bash
hcloud WorkspaceApp ListPolicyTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  items.[N].id
    string    策略组的唯一标识。
  items.[N].name
    string    策略组名称。
  items.[N].priority
    integer    优先级。
  items.[N].description
    string    服务器组描述。
  items.[N].create_time
    string    策略组创建时间。
  items.[N].update_time
    string    策略组更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "create_time": "2023-05-29T07:39:50.509Z",
      "description": "test0001",
      "id": "572947120093396992",
      "name": "test0001",
      "priority": 0,
      "update_time": "2023-05-29T07:39:50.509Z"
    },
    {
      "create_time": "2023-05-29T07:30:03.324Z",
      "description": "",
      "id": "572944657261002752",
      "name": "tsfasdfas",
      "priority": 0,
      "update_time": "2023-05-29T07:30:03.324Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
