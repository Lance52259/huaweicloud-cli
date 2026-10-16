# ShowLatestExportTaskByType

查询导出任务信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/export-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    **参数解释**:
    导出任务ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --export_task_type
    optional    string    query    **参数解释**:
    导出任务类型
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

```bash
hcloud HSS ShowLatestExportTaskByType --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**：
    任务ID
    **取值范围**：
    字符长度1-64位
  task_name
    string    **参数解释**：
    任务名称
    **取值范围**：
    字符长度1-128位
  task_status
    string    **参数解释**：
    导出任务状态
    **取值范围**：
    - success：成功
    - failure：失败
    - running：运行中
  file_id
    string    **参数解释**：
    文件ID
    **取值范围**：
    字符长度1-64位
  file_name
    string    **参数解释**：
    文件名
    **取值范围**：
    字符长度1-255位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "file_id": "sha256xxxx",
  "file_name": "test",
  "task_id": "test",
  "task_name": "test",
  "task_status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
