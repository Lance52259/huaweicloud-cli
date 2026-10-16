# ListCollectorParserTemplate

列出采集解析器模板

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/logstash/parsers/templates`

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
    optional    string    query    解析器相关描述
  --limit
    optional    integer    query    每页数量
  --offset
    optional    integer    query    第几页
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
    optional    string    query    排序字段
  --title
    optional    string    query    解析器标题
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorParserTemplate/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorParserTemplate/v1 --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

```bash
hcloud SecMaster ListCollectorParserTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    计数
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
  "count": 11,
  "records": [
    {
      "description": "AWS ALB log",
      "parser_id": "aa598ec2-a0ad-42cd-91c0-bba2a0cdf0d8",
      "title": "AWS ALB log"
    },
    {
      "description": "Nginx log analysis",
      "parser_id": "7d9c9eda-9dc8-4551-ad9d-8e750395a846",
      "title": "Nginx log analysis"
    },
    {
      "description": "Analysis of LTS (LTS FLOW) log",
      "parser_id": "89630cfd-6a8e-45c7-8ead-146b6ae61b23",
      "title": "Analysis of LTS (LTS FLOW) log"
    },
    {
      "description": "Analysis of Anheng tamper-proof log",
      "parser_id": "4b1e289a-81b1-4ad4-aefc-f0081c655816",
      "title": "Analysis of Anheng tamper-proof log"
    },
    {
      "description": "Analysis of Netherhead Host Security Log",
      "parser_id": "ba81bbb0-0469-46d9-8e0c-b16cd2086cf9",
      "title": "Analysis of Netherhead Host Security Log"
    },
    {
      "description": "Analysis of Zhongchuang Anti-tampering Log",
      "parser_id": "aec160e5-051c-4dc4-ac98-c7275cfdd552",
      "title": "Analysis of Zhongchuang Anti-tampering Log"
    },
    {
      "description": "Analysis of Anheng WAF log",
      "parser_id": "cf3570a5-a195-4550-b796-7d2bcdd2897e",
      "title": "Analysis of Anheng WAF log"
    },
    {
      "description": "Analysis of Audit Log in Anheng Database",
      "parser_id": "03c247a2-d346-4033-b849-420460d4b539",
      "title": "Analysis of Audit Log in Anheng Database"
    },
    {
      "description": "Analysis of Anheng Audit Log",
      "parser_id": "a03d08c7-4eff-46d1-a63c-97f4cd3a1ae6",
      "title": "Analysis of Anheng Audit Log"
    },
    {
      "description": "Analysis of euleros system log",
      "parser_id": "49304666-bc4f-4140-9769-3704c726ebb7",
      "title": "Analysis of euleros system log"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
