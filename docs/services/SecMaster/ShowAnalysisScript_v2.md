# ShowAnalysisScript

查看分析脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/analysis-scripts/{{analysis_script_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --analysis_script_id
    required    string    path    分析脚本 ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowAnalysisScript/v2 --cli-profile=profileName --project_id=value --analysis_script_id=value --workspace_id=value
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
{
  "category": "ANALYSIS",
  "create_by": "97a32a8e599744d894c47c6fde4a239c",
  "create_time": 1768202763261,
  "description": "faasdf",
  "directory": "test2",
  "owner": "faf",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "script": "select * from i_sec_hss_vul limit 1",
  "script_id": "b41eb543-25b6-4f78-8907-64b73b93c463",
  "script_name": "sousuososu",
  "script_type": "SEC_MASTER_SQL",
  "update_by": "test_user",
  "update_time": 1768295636672,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
