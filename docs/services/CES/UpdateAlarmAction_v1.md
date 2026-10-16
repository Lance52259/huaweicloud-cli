# UpdateAlarmAction

启动或停止一条告警规则。
告警规则V1接口只支持配置单资源单策略规则，建议使用[批量启停告警规则](BatchEnableAlarmRules.xml)与前端功能配套使用。


- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    **参数解释**：
    告警规则ID，
    **约束限制**：
    不涉及。
    **取值范围**：
    以al开头，后跟22位由字母或数字组成的字符串。长度为24个字符。
    **默认取值**：
    不涉及。
  --alarm_enabled
    required    boolean    body    **参数解释**：
    告警是否启用
    **约束限制**：
    不涉及
    **取值范围**：
    - true：开启告警
    - false：关闭告警
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CES UpdateAlarmAction/v1 --cli-profile=profileName --project_id=value --alarm_id=value --alarm_enabled=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
