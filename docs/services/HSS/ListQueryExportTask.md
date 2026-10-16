# ListQueryExportTask

查询导出任务信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/export-task/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --task_id
    required    string    path    任务id
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
```

## 请求示例

```bash
hcloud HSS ListQueryExportTask --cli-profile=profileName --project_id=value --task_id=value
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
  "file_id": "b3e83d25-d92f-4963-a293-e056e81ec44d",
  "file_name": "hss-vul-vul-zh-xxxxxxxx.zip",
  "task_id": "94ad7efb-xxxxx-46ed-99bf-dcd8c1c75dc2",
  "task_name": "vul_vul_xxxxxxx_export_task",
  "task_status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
