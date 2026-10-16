# ListAuditlogLinks

获取审计日志下载链接。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/auditlog-links`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --ids.[N]
    required    array<string>    body    审计日志ID列表，限制50条以内。
```

## 请求示例

1. 执行 `hcloud DDS ListAuditlogLinks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListAuditlogLinks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ListAuditlogLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  links.[N]
    array<string>    审计日志下载链接列表，有效时间5分钟。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "links": [
    "https://obs.domainname.com/ddsbucket.username.1/xxxxxx",
    "https://obs.domainname.com/ddsbucket.username.2/xxxxxx"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
