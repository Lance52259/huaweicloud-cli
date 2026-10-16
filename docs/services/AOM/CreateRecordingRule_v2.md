# CreateRecordingRule

该接口用于给Prometheus实例创建预聚合规则。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/{{prometheus_instance}}/aom/api/v1/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --prometheus_instance
    required    string    path    prometheus实例id。
  --recording_rule
    required    string    body    预聚合规则。
    待创建的预聚合规则详细信息。支持如下子参数：
    - groups：规则组。一份RecordingRule.yaml可以配置多组规则组。
    - name：规则组名称。规则组名称必须唯一。
    - interval：规则组的执行周期。默认60s。（可选）
    - rules：规则。一个规则组可以包含多条规则。
    - record：规则的名称。聚合规则的名称必须符合  [Prometheus指标名称规范](https://prometheus.io/docs/concepts/data_model/#metric-names-and-labels)。 
    - expr：计算表达式。Prometheus监控将通过该表达式计算得出预聚合指标。计算表达式必须符合[PromQL](https://prometheus.io/docs/prometheus/latest/querying/basics/)。
    - labels：指标的标签。标签必须符合[Prometheus指标标签规范](https://prometheus.io/docs/concepts/data_model/#metric-names-and-labels)。（可选）
```

## 请求示例

```bash
hcloud AOM CreateRecordingRule/v2 --cli-profile=profileName --project_id=value --prometheus_instance=value --recording_rule=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
""
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.5001019",
  "error_msg": "recording rule exist for the prometheus instance"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
