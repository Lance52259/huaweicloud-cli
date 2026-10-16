# ShowEvent

查询事件定义

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/events/{{event_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --event_id
    required    string    path    事件ID
```

## 请求示例

```bash
hcloud CloudDC ShowEvent --cli-profile=profileName --project_id=value --event_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    事件码
  status
    string    状态
  name_cn
    string    事件中文名称
  name_en
    string    事件英文名称
  effect_cn
    string    事件中文影响
  effect_en
    string    事件英文影响
  suggestion_cn
    string    事件中文处理建议
  suggestion_en
    string    事件英文处理建议
  reason_cn
    string    事件中文原因
  reason_en
    string    事件英文原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "",
  "effect_cn": "",
  "effect_en": "",
  "name_cn": "",
  "name_en": "",
  "reason_cn": "",
  "reason_en": "",
  "status": "",
  "suggestion_cn": "",
  "suggestion_en": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
