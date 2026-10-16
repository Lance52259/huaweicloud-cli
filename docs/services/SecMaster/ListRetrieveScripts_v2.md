# ListRetrieveScripts

列出检索脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    **参数解释：**
    查询数据限制
    **取值范围：**
    0-1000
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --script_name
    optional    string    query    脚本名称
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
  --table_id
    optional    string    query    表ID
```

## 请求示例

1. 执行 `hcloud SecMaster ListRetrieveScripts/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListRetrieveScripts/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "script_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "table_id": "value"
  }
}
```

```bash
hcloud SecMaster ListRetrieveScripts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  listcount
    integer    计数
  records.[N].script_id
    string    UUID
  records.[N].project_id
    string    项目ID
  records.[N].workspace_id
    string    工作空间ID
  records.[N].script_name
    string    脚本名称
  records.[N].table_id
    string    UUID
  records.[N].category
    string    **参数解释**:
    脚本分类
    - RETRIEVE 检索
    - ANALYSIS 分析
    
    **约束限制**
    不涉及
    **取值范围**:
    - RETRIEVE
    - ANALYSIS
    
    **默认值**
    不涉及
  records.[N].directory
    string    脚本目录分组名称，长度在1到256个字符之间。
  records.[N].description
    string    脚本的相关描述信息，长度在1到1024个字符之间。
  records.[N].script
    string    脚本内容，长度在1到10240个字符之间。
  records.[N].create_by
    string    Iam用户ID
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].update_by
    string    Iam用户ID
  records.[N].update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
