# CreateReportExcel

根据任务ID创建报告Excel

- 云服务：DevSecurity（DevSecurity）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sbc/report/excel/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    任务ID，创建任务时返回的ID
  --locale
    required    string    query    语言
```

## 请求示例

```bash
hcloud DevSecurity CreateReportExcel --cli-profile=profileName --project_id=value --id=value --locale=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    任务ID，创建任务时返回的ID
  data.result
    string    创建是否成功，成功时返回success，失败时返回failure
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "00000000-0000-0000-0000-000000000000",
    "result": "success"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
