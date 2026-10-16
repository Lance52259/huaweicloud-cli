# ListDirectories

列出目录分组

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/directories`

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
    required    string    query    **参数解释**:
    目录类型
    - TABLE 表
    - PIPE 管道
    - RETRIEVE_SCRIPT 检索脚本
    - ANALYSIS_SCRIPT 分析脚本
    - DATA_TRANSFORMATION 数据加工
    - ALERT_RULE 告警规则
    
    **约束限制**
    不涉及
    **取值范围**:
    - TABLE
    - PIPE
    - RETRIEVE_SCRIPT
    - ANALYSIS_SCRIPT
    - DATA_TRANSFORMATION
    - ALERT_RULE
    
    **默认值**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ListDirectories/v2 --cli-profile=profileName --project_id=value --workspace_id=value --category=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID
  workspace_id
    string    工作空间ID
  directories.[N]
    array<string>    directory 目录分组
  directory_i18ns.[N].directory
    string    directory 目录分组
  directory_i18ns.[N].directory_en
    string    directory 目录分组
  directory_i18ns.[N].directory_fr
    string    directory 目录分组
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "directories": [
    "1"
  ],
  "directory_i18ns": [
    {
      "directory": "1",
      "directory_en": "1",
      "directory_fr": "1"
    }
  ],
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
