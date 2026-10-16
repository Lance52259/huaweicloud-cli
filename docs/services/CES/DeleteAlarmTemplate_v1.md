# DeleteAlarmTemplate

根据ID删除自定义告警模板。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`DELETE /V1.0/{{project_id}}/alarm-template/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    **参数解释**：
    自定义告警模板的ID，如：at1603330892378wkDm77y6B
    **约束限制**：
    不涉及
    **取值范围**：
    以at开头，后跟字母、数字，长度最长为64
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CES DeleteAlarmTemplate/v1 --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
