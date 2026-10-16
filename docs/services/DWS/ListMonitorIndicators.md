# ListMonitorIndicators

查询性能监控指标。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dms/metric-data/indicators`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWS ListMonitorIndicators --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].indicator_name
    string    **参数解释**：
    监控指标名称。
    **取值范围**：
    不涉及。
  [N].plugin_name
    string    **参数解释**：
    采集模块名称。
    **取值范围**：
    不涉及。
  [N].default_collect_rate
    string    **参数解释**：
    默认采集频率。
    **取值范围**：
    不涉及。
  [N].support_datastore_version
    string    **参数解释**：
    支持的集群版本。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "default_collect_rate": "30",
    "indicator_name": "cluster.cpu_usage",
    "plugin_name": "CpuStat",
    "support_datastore_version": "8.0.0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
