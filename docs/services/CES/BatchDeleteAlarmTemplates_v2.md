# BatchDeleteAlarmTemplates

批量删除自定义告警模板

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/alarm-templates/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --delete_associate_alarm
    required    boolean    body    **参数解释**：
    如果告警模板关联了告警规则，是否级联删除告警规则。    
    **约束限制**：
    不涉及。
    **取值范围**：
    true代表级联删除，false代表只删除告警模板。          
    **默认取值**：
    false。
  --template_ids.[N]
    required    array<string>    body    **参数解释**：
    告警模板的ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。          
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES BatchDeleteAlarmTemplates/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchDeleteAlarmTemplates/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "delete_associate_alarm": true,
    "template_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchDeleteAlarmTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_ids.[N]
    array<string>    **参数解释**：
    告警模板的ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。          
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_ids": [
    "at1628592157541dB1klWgY6"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
