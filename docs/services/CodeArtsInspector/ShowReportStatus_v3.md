# ShowReportStatus

获取网站扫描PDF报告生成状态

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/webscan/report/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud CodeArtsInspector ShowReportStatus/v3 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  report_status
    string    PDF报告生成状态:
      * ungenerated - 未生成
      * generating - 生成中
      * generated - 已生成
      * failed - 生成失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "report_status": "generated",
  "task_id": "017281b97c9845b08174895992ba179643028"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
