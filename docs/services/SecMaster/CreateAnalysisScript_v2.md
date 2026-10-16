# CreateAnalysisScript

创建分析脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/analysis-scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --category
    required    string    body    **参数解释**:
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
  --script
    required    string    body    脚本内容，长度在1到10240个字符之间。
  --script_name
    required    string    body    脚本名称
  --script_type
    required    string    body    **参数解释**:
    分析脚本类型
    - SEC_MASTER_SQL 安全云脑SQL
    - RETRIEVE_SQL 检索SQL
    
    **约束限制**
    不涉及
    **取值范围**:
    - SEC_MASTER_SQL
    - RETRIEVE_SQL
    
    **默认值**
    不涉及
  --description
    optional    string    body    脚本的相关描述信息，长度在1到1024个字符之间。
  --directory
    optional    string    body    脚本目录分组名称，长度在1到256个字符之间。
  --owner
    optional    string    body    Iam用户ID
  --retrieve_table_id
    optional    string    body    UUID
  --retrieve_table_name
    optional    string    body    表名
  --script_params.[N].key
    optional    string    body    键 key
  --script_params.[N].value
    optional    string    body    值 value
```

## 请求示例

1. 执行 `hcloud SecMaster CreateAnalysisScript/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateAnalysisScript/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "category": "value",
    "description": "value",
    "directory": "value",
    "owner": "value",
    "retrieve_table_id": "value",
    "retrieve_table_name": "value",
    "script": "value",
    "script_name": "value",
    "script_params": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "script_type": "value"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateAnalysisScript/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_id
    string    UUID
  project_id
    string    项目ID
  workspace_id
    string    工作空间ID
  script_name
    string    脚本名称
  category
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
  directory
    string    脚本目录分组名称，长度在1到256个字符之间。
  description
    string    脚本的相关描述信息，长度在1到1024个字符之间。
  script_type
    string    **参数解释**:
    分析脚本类型
    - SEC_MASTER_SQL 安全云脑SQL
    - RETRIEVE_SQL 检索SQL
    
    **约束限制**
    不涉及
    **取值范围**:
    - SEC_MASTER_SQL
    - RETRIEVE_SQL
    
    **默认值**
    不涉及
  retrieve_table_id
    string    UUID
  script
    string    脚本内容，长度在1到10240个字符之间。
  owner
    string    Iam用户ID
  script_params.[N].key
    string    键 key
  script_params.[N].value
    string    值 value
  create_by
    string    Iam用户ID
  create_time
    integer    毫秒时间戳
  update_by
    string    Iam用户ID
  update_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
