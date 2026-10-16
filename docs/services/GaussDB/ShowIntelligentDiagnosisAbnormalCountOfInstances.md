# ShowIntelligentDiagnosisAbnormalCountOfInstances

获取各指标的异常实例数。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/diagnosis-instance-count`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
```

## 请求示例

```bash
hcloud GaussDB ShowIntelligentDiagnosisAbnormalCountOfInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  diagnosis_info.[N].metric_name
    string    指标名称。
  diagnosis_info.[N].count
    integer    实例数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diagnosis_info": [
    {
      "count": 8,
      "metric_name": "high_pressure"
    },
    {
      "count": 0,
      "metric_name": "insufficient_capacity"
    },
    {
      "count": 0,
      "metric_name": "slow_sql_frequency"
    },
    {
      "count": 0,
      "metric_name": "mem_overrun"
    },
    {
      "count": 0,
      "metric_name": "connections_exceed"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
