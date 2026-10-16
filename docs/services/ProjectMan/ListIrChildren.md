# ListIrChildren

查询IR下的子节点

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/irs/{{ir_id}}/children`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ir_id
    required    string    path    IR的id
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --limit
    required    integer    query    一次返回的数据,最小1,最大100
  --offset
    required    integer    query    查询偏移量
  --query_type
    required    string    query    查询类型，可选IR或ITEMS，IR表示仅查询子IR，ITEMS表示仅查询子工作项
```

## 请求示例

1. 执行 `hcloud ProjectMan ListIrChildren --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListIrChildren --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ir_id": "value",
    "program_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "query_type": "value"
  }
}
```

```bash
hcloud ProjectMan ListIrChildren --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  irs.[N]
    array<string>    子IR或子工作项 信息
  total
    integer    总是
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "irs": [
    {
      "accept_status": "待接纳",
      "assigned_cc": [
        "string"
      ],
      "assigned_to": "string",
      "child_count": 0,
      "created_time": 1623123226808,
      "creator": "string",
      "custom_fields": [
        {
          "field_id": "1",
          "label": "标题",
          "name": "Subject",
          "option_source": "Text",
          "type": "SingleLineText"
        }
      ],
      "description": "创建IR样例",
      "done_ratio": "0%",
      "dst_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "importance": "一般",
      "ir_id": "4647241055560245248",
      "node_type": "TBD_IR",
      "parent": "4647409374213619712",
      "plan_due_date": "2021-07-18",
      "plan_start_date": "2021-07-08",
      "priority": "低",
      "project": {
        "name": "ceshi",
        "project_id": "a42e8ea594dc45bfbbe444073d4c1d6a"
      },
      "region": "cn-north-7",
      "sequence": "7292456",
      "src_program": {
        "name": "样例空间",
        "program_id": "0e7fbbbc472a4693a1835988f2fff76b"
      },
      "status": "新建",
      "subject": "创建IR样例",
      "tags": [
        "string"
      ],
      "tracker_id": 7,
      "updated_time": 1623404966015,
      "updater": "string"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
