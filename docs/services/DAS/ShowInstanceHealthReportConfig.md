# ShowInstanceHealthReportConfig

查询实例的健康报告模板配置，未配置时template_id等字段为null，表示使用完整版模板。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/health-report-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DAS ShowInstanceHealthReportConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID。
  template_id
    integer    关联的模板ID，未配置时为null。
  template_name
    string    关联的模板名称，未配置时为null。
  system
    boolean    关联的模板是否为系统预设模板，未配置时为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
  "system": false,
  "template_id": 1001,
  "template_name": "自定义精简模板"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
