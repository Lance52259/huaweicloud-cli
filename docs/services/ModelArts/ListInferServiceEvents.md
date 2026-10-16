# ListInferServiceEvents

该接口适用于需要监控和管理在线服务事件的场景，例如用户或运维人员需要定期检查服务的日志事件，以及时发现和处理问题。通过调用此接口，用户可以获取当前在线服务的所有事件记录，包括事件类型、事件信息、时间、发生次数等信息。用户必须具有查询服务事件列表的权限，才能成功访问该接口。获取成功后，返回事件列表；若失败，返回具体的错误信息。常见异常包括权限验证错误、服务状态错误和参数验证错误。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    服务ID。
    **默认取值：**
    不涉及。
  --end_time
    optional    integer    query    **参数解释：**
    事件结束时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    毫秒级时间戳，13位数字。
    **默认取值：**
    不涉及。
  --event_info_key
    optional    string    query    **参数解释：**
    事件信息过滤关键字。
    **约束限制：**
    不支持'";%_*!@#$&\这些字符的查询。
  --event_type
    optional    string    query    **参数解释：**
    在线服务事件类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - NORMAL：正常
    - ABNORMAL：异常
    - WARNING：警告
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
    offset必须是limit的整数倍。
    **取值范围：**
    不涉及。
    **默认取值：**
    0。
  --sort_dir
    optional    string    query    **参数解释：**
    排序方式。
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
  --start_time
    optional    integer    query    **参数解释：**
    事件开始时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    毫秒级时间戳，13位数字。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ListInferServiceEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListInferServiceEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "end_time": 1,
    "event_info_key": "value",
    "event_type": "value",
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": 1
  }
}
```

```bash
hcloud ModelArts ListInferServiceEvents --cli-profile=profileName --cli-jsonInput=request.json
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
    每一页的数量。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    服务事件ID。
    **取值范围：**
    不涉及。
  data.[N].service_id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    不涉及。
  data.[N].service_version_id
    string    **参数解释：**
    服务版本ID。
    **取值范围：**
    不涉及。
  data.[N].event_count
    integer    **参数解释：**
    服务事件发生计数
    **取值范围：**
    不涉及。
  data.[N].event_type
    string    **参数解释：**
    服务事件类型：NORMAL/ABNORMAL/WARNING
    **取值范围：**
    不涉及。
  data.[N].event_info
    string    **参数解释：**
    服务事件信息（英文）
    **取值范围：**
    不涉及。
  data.[N].event_info_cn
    string    **参数解释：**
    服务事件信息（中文）
    **取值范围：**
    不涉及。
  data.[N].create_at
    integer    **参数解释：**
    服务事件第一次发生时间
    **取值范围：**
    不涉及。
  data.[N].update_at
    integer    **参数解释：**
    服务事件最后发生时间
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
      "create_at": 1730446221357,
      "event_count": 1,
      "event_info": "Start to deploy service [xxx], version: 0.0.1, id: dcbadcba-dcba-dcba-dcba-dcbadcbadcba.",
      "event_info_cn": "开始部署服务【xxx】，版本：0.0.1，ID：dcbadcba-dcba-dcba-dcba-dcbadcbadcba。",
      "event_type": "NORMAL",
      "id": "abcdabcd-abcd-abcd-abcd-abcdabcdabcd",
      "service_id": "dcbadcba-dcba-dcba-dcba-dcbadcbadcba",
      "service_version_id": "dcbadcba-dcba-dcba-dcba-dcbadcbadcba",
      "update_at": 1730446221357
    },
    {
      "create_at": 1730446254868,
      "event_count": 1,
      "event_info": "Service [xxx] create success.",
      "event_info_cn": "服务【xxx】部署成功",
      "event_type": "NORMAL",
      "id": "abcdabcd-abcd-abcd-abcd-abcdabcdabcd",
      "service_id": "dcbadcba-dcba-dcba-dcba-dcbadcbadcba",
      "service_version_id": "dcbadcba-dcba-dcba-dcba-dcbadcbadcba",
      "update_at": 1730446254868
    }
  ],
  "pages": 1,
  "size": 10,
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
