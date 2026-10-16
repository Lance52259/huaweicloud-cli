# ShowWdrSnapshotStatus

查询WDR快照开关状态。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshot/status`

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
hcloud GaussDBforopenGauss ShowWdrSnapshotStatus --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    开关状态。
    **取值范围**：
    - ON：WDR快照开启。
    - OFF：WDR快照关闭。
  start_time
    string    **参数解释**：
    快照生成的最早时间，格式为“yyyy-mm-dd hh:mm:ss timezone”。其中timezone是指指时区偏移量，例如北京时间偏移显示为+08。若内核未生成快照，则该值为空。
    **取值范围**：
    不涉及。
  end_time
    string    **参数解释**：
    快照生成的最新时间，格式为“yyyy-mm-dd hh:mm:ss timezone”。其中timezone是指指时区偏移量，例如北京时间偏移显示为+08。若内核未生成快照，则该值为空。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2024-02-27 12:31:40.153449+08",
  "start_time": "2024-02-23 16:31:16.309938+08",
  "status": "ON"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
