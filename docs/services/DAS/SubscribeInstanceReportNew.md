# SubscribeInstanceReportNew

订阅实例报告

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/health-report/{{instance_id}}/subscribe-instance-report`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --endpoint
    required    string    body    地址
  --level
    required    string    body    风险等级
  --protocol
    required    string    body    协议
  --service_uri
    required    string    body    服务URI
  --topic
    required    string    body    主题
  --topic_urn
    required    string    body    主题地址
  --bucket_name
    optional    string    body    桶名
```

## 请求示例

1. 执行 `hcloud DAS SubscribeInstanceReportNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS SubscribeInstanceReportNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket_name": "value",
    "endpoint": "value",
    "level": "value",
    "protocol": "value",
    "service_uri": "value",
    "topic": "value",
    "topic_urn": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS SubscribeInstanceReportNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
