# ListCollectorParsers

列出采集解析器

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --description
    optional    string    query    相关描述
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
  --query_type
    optional    string    query    **参数解释**:
    查询类型
    - QUICK 快速
    - GENERAL 常规
    
    **约束限制**
    不涉及
    **取值范围**:
    - QUICK
    - GENERAL
    
    **默认值**
    不涉及
  --sort_dir
    optional    string    query    **参数解释**:
    目录排序
    - asc 升序排列
    - desc 降序排列
    
    **约束限制**
    不涉及
    **取值范围**:
    - asc
    - desc
    
    **默认值**
    不涉及
  --sort_key
    optional    integer    query    排序字段
  --title
    optional    string    query    标题
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorParsers/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorParsers/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "description": "value",
    "limit": 1,
    "offset": 1,
    "query_type": "value",
    "sort_dir": "value",
    "sort_key": 1,
    "title": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorParsers/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
  records.[N].channel_refer_count
    integer    数值
  records.[N].description
    string    描述信息
  records.[N].parser_id
    string    UUID
  records.[N].title
    string    相关标题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 4,
  "records": [
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "c6c4f2e7-efbd-49c0-a049-f459db92ae5a",
      "title": "test001"
    },
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "58b6a141-2672-4b2d-98ea-16612e7da9b3",
      "title": "gusb-test12"
    },
    {
      "channel_refer_count": 0,
      "description": "ASDFSADF",
      "parser_id": "8f5786c7-27ec-4b02-9dd8-c638018eea57",
      "title": "ASFDSADFSADF"
    },
    {
      "channel_refer_count": 0,
      "description": "",
      "parser_id": "d0c7fce6-72e0-4e8e-877f-b8496720bfe5",
      "title": "111111"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
