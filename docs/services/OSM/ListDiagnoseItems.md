# ListDiagnoseItems

根据itemIds查询指定的诊断检查项执行结果

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2.0/servicerequest/diagnose/job/show-items`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --item_ids
    optional    string    body    诊断项id列表
  --job_id
    optional    string    body    job id
```

## 请求示例

```bash
hcloud OSM ListDiagnoseItems --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
  item_results.[N].status
    integer    状态
  item_results.[N].level
    integer    检查项风险等级
  item_results.[N].suggestion
    string    检查项修复建议
  item_results.[N].response
    string    检查项response
  item_results.[N].check_id
    string    检查项ID
  item_results.[N].check_name
    string    检查项名称
  item_results.[N].check_name_en
    string    检查项英文名称
  item_results.[N].suggestion_url
    string    检查项修复建议URL
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "item_results": [
    {
      "check_id": "string",
      "check_name": "string",
      "check_name_en": "string",
      "level": 0,
      "response": "string",
      "status": 0,
      "suggestion": "string",
      "suggestion_url": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
