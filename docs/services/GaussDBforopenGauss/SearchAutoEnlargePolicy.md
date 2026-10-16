# SearchAutoEnlargePolicy

查询磁盘自动扩容策略。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auto-enlarge-policy`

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
hcloud GaussDBforopenGauss SearchAutoEnlargePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_option
    boolean    **参数解释**:
    磁盘自动扩容开关。
    **取值范围**:
    不涉及。
  limit_volume_size
    integer    **参数解释**:
    存储自动扩容上限。
    **取值范围**:
    不涉及。
  min_volume_size
    integer    **参数解释**:
    最小扩容磁盘容量。
    **取值范围**:
    不涉及。
  max_volume_size
    integer    **参数解释**:
    最大扩容磁盘容量。
    **取值范围**:
    不涉及。
  trigger_available_percent
    integer    **参数解释**:
    可用存储空间率。
    **取值范围**:
    不涉及。
  percents.[N]
    array<integer>    **参数解释**:
    空间率集合。
    **取值范围**:
    不涉及。
  step_size
    integer    **参数解释**:
    扩容步长，固定大小扩容方式。
    **取值范围**:
    不涉及。
  step_percent
    integer    **参数解释**:
    扩容步长，百分比扩容方式。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit_volume_size": 200,
  "max_volume_size": 240,
  "min_volume_size": 160,
  "percents": [
    20,
    25,
    50
  ],
  "step_percent": null,
  "step_size": 200,
  "switch_option": true,
  "trigger_available_percent": 20
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
