# ListCollectorConnections

列表采集连接

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/connections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --connection_type
    optional    string    query    **参数解释**:
    连接类型
    - FILTER 过滤
    - INPUT 输入
    - OUTPUT 输出
    
    **约束限制**
    不涉及
    **取值范围**:
    - FILTER
    - INPUT
    - OUTPUT
    
    **默认值**
    不涉及
  --description
    optional    string    query    相关描述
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
    optional    string    query    标题
```

## 请求示例

1. 执行 `hcloud SecMaster ListCollectorConnections/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListCollectorConnections/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "connection_type": "value",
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
hcloud SecMaster ListCollectorConnections/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  records.[N].connection_id
    string    UUID
  records.[N].connection_type
    string    **参数解释**:
    连接类型
    - FILTER 过滤
    - INPUT 输入
    - OUTPUT 输出
    
    **约束限制**
    不涉及
    **取值范围**:
    - FILTER
    - INPUT
    - OUTPUT
    
    **默认值**
    不涉及
  records.[N].description
    string    描述信息
  records.[N].info
    string    描述信息
  records.[N].module_id
    string    UUID
  records.[N].template_title
    string    相关标题
  records.[N].title
    string    相关标题
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "records": [
    {
      "channel_refer_count": 3,
      "connection_id": "add4a241-f9c4-44fc-a6a9-d9e2e2b3db09",
      "connection_type": "INPUT",
      "description": "test-udp",
      "info": "server \njson",
      "module_id": "ed908d71-1d43-4047-8c78-54530e640c63",
      "template_title": "Tcp",
      "title": "mytcp"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
