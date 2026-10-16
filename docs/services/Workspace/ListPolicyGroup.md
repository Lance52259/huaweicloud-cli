# ListPolicyGroup

查询策略组概要信息列表，不包含策略信息以及应用对象信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/policy-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    string    query    策略组描述。
  --is_group_name_accurate
    optional    boolean    query    策略组名字精确查询。
  --limit
    optional    integer    query    用于分页查询，返回策略组数量的限制。如果不指定，则返回所有符合条件的策略组。范围0~100。
  --offset
    optional    integer    query    用于分页查询，查询的起始记录序号，范围0~1000。
  --policy_group_id
    optional    string    query    根据策略组ID过滤结果。
  --policy_group_name
    optional    string    query    根据策略组名字过滤结果。
  --priority
    optional    integer    query    根据优先级过滤结果。所带的值需要满足现有策略组已有最大优先级值。
  --update_time
    optional    string    query    根据更新时间过滤结果。时间格式满足：yyyy-MM-dd HH:mm:ss。
```

## 请求示例

1. 执行 `hcloud Workspace ListPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListPolicyGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": "value",
    "is_group_name_accurate": true,
    "limit": 1,
    "offset": 1,
    "policy_group_id": "value",
    "policy_group_name": "value",
    "priority": 1,
    "update_time": "value"
  }
}
```

```bash
hcloud Workspace ListPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_groups.[N].policy_group_id
    string    策略组ID。
  policy_groups.[N].policy_group_name
    string    策略组名称。
  policy_groups.[N].priority
    integer    优先级。
  policy_groups.[N].update_time
    string    更新日期。
  policy_groups.[N].description
    string    策略组描述。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_groups": [
    {
      "description": "策略组描述1。",
      "policy_group_id": "8ac225c2781f230a01781f29b2e7xxxx",
      "policy_group_name": "策略组1",
      "priority": 1,
      "update_time": "2021-03-12 12:02:01"
    },
    {
      "description": "策略组描述2。",
      "policy_group_id": "8ac225c2781edb0d01781edde3f4xxxx",
      "policy_group_name": "策略组2",
      "priority": 2,
      "update_time": "2021-03-12 09:06:44"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
