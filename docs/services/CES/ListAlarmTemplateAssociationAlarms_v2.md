# ListAlarmTemplateAssociationAlarms

查询告警模板关联的告警规则列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/alarm-templates/{{template_id}}/association-alarms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    **参数解释**：
    告警模板的ID。    
    **约束限制**：
    不涉及。
    **取值范围**：
    以at开头，后跟字母、数字，长度为[2,64]个字符。          
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    分页大小
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[1,100]
    **默认取值**：
    100
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量
    **约束限制**：
    不涉及
    **取值范围**：
    整数，[0,10000]
    **默认取值**：
    0
```

## 请求示例

```bash
hcloud CES ListAlarmTemplateAssociationAlarms/v2 --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarms.[N].alarm_id
    string    **参数解释**：
    告警模板的ID。 
    **取值范围**：   
    以al开头，后跟22位由字母或数字组成的字符串。长度为24个字符。
  alarms.[N].name
    string    **参数解释**：
    告警规则名称。    
    **取值范围**：
    只能为字母、数字、汉字、-或_，长度为[1,128]个字符
  alarms.[N].description
    string    **参数解释**：
    告警规则描述。    
    **取值范围**：
    长度为[0,256]个字符。
  count
    integer    **参数解释**：
    告警规则列表总数。    
    **取值范围**：
    取值范围为0-1000.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarms": [
    {
      "alarm_id": "al12345678901234567890",
      "description": "告警规则列表",
      "name": "test"
    }
  ],
  "count": 100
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
