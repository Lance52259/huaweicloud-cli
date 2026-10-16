# ShowAiOpsSetting

CSS服务提供智能运维功能的定时检测，支持每日定时检测集群的潜在风险。此接口用于获取智能运维定时检测设置。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ai-ops/setting`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    指定查询的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CSS ShowAiOpsSetting/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  check_type
    string    **参数解释**：
    检测类型。
    **取值范围**：
    - full_detection：  全量检测项。
    - unavailability_detection： 集群不可用检测项。
    - partial_detection： 全量检测项中选取其中部分检测项进行检测，具体检测项需要设置check_items。
  check_items.[N]
    array<string>    **参数解释**：
    全量检测项中选取其中部分检测项进行检测，输入检测项列表，当check_type为partial_detection时有效。
    **取值范围**：
    不涉及
  period
    string    **参数解释**：
    智能运维自动检测时间，格式为时间加时区，例如："00:00 GMT+08:00"。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_items": [
    "nodeDiskCheck",
    "dataNodeDiskBalanceCheck"
  ],
  "check_type": "full_detection",
  "period": "23:00 GMT+08:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
