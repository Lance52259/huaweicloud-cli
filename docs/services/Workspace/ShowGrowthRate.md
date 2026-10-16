# ShowGrowthRate

查询指标环比值。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/statistics/growth-rate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --metric_name
    required    string    query    指标名称。
  --dim
    optional    string    query    指标维度 | 目前最大支持3个维度，必须从0开始；维度格式为dim.{i}=key,value，key的最大长度32，value的最大长度为256。 单维度：dim.0=instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d 多维度：dim.0=key,value&dim.1=key,value。
  --grow_period
    optional    string    query    环比周期 | DAY - 天 MONTH - 月。
```

## 请求示例

```bash
hcloud Workspace ShowGrowthRate --cli-profile=profileName --project_id=value --metric_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  growth_rate
    number    环比值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "growth_rate": 0.1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
