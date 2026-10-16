# ListFeatures

查询当前实例高级特性列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/advance-features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListFeatures --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  features.[N].name
    string    特性名称。
  features.[N].status
    string    特性是否开启。
  features.[N].description
    string    特性中文描述。
  features.[N].type
    string    特性值类型。
  features.[N].value
    string    特性值。
  features.[N].range
    string    特性值范围。
  features.[N].range_description
    string    特性范围描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "features": [
    {
      "description": "防篡改",
      "name": "ledger",
      "range": "on|off",
      "range_description": "on代表开启，off代表关闭。",
      "status": "on",
      "type": "boolean",
      "value": "on"
    },
    {
      "description": "应用无损切换",
      "name": "alt",
      "range": "0-3600",
      "range_description": "0表示关闭计划外应用无损透明设置，大于0表示开启。对应值表示在计划外应用无损透明特性中，session异常断开或者主备切换DN升主后暂时不回收旧版本数据的时间（单位为秒）。",
      "status": "off",
      "type": "integer",
      "value": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
