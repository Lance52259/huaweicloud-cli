# ListDataTransformationMetrics

数据加工总览

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/data-transformations/metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ListDataTransformationMetrics/v2 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status.metric.{*}
    integer    表示一个 Map<String, Integer>，用于存储整数类型的指标
  status.category
    string    目录状态相关描述
  usage.metric.{*}
    number    表示一个 Map<String, BigDecimal>，用于存储高精度数值类型的指标
  usage.category
    string    目录状态相关描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": {
    "category": "STATUS",
    "metric": {
      "ENABLED": 5
    }
  },
  "usage": {
    "category": "USAGE",
    "metric": {
      "UNUSED": 196.25,
      "USED": 33.75
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
