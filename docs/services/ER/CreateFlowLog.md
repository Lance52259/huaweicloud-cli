# CreateFlowLog

给ER实例创建流日志。

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/flow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    幂等性标识
  --er_id
    required    string    path    企业路由器实例ID
  --flow_log.log_group_id
    required    string    body    日志组ID。请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --flow_log.log_store_type
    required    string    body    流日志的存储类型:
    - LTS: 云日志服务器存储
  --flow_log.log_stream_id
    required    string    body    日志主题ID。请在云日志服务中获取，详情请参见《云日志服务用户指南》。
  --flow_log.name
    required    string    body    流日志名称
  --flow_log.resource_id
    required    string    body    要采集的资源ID
  --flow_log.resource_type
    required    string    body    流日志采集的资源类型:
      - VPC连接
      - 虚拟网关连接
      - 对等连接
  --flow_log.description
    optional    string    body    流日志描述
```

## 请求示例

1. 执行 `hcloud ER CreateFlowLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ER CreateFlowLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "flow_log": {
      "description": "value",
      "log_group_id": "value",
      "log_store_type": "value",
      "log_stream_id": "value",
      "name": "value",
      "resource_id": "value",
      "resource_type": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ER CreateFlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "flow_log": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "ER流日志",
    "enabled": true,
    "id": "b216bc1d-5963-41a7-89f9-779a5128c5ac",
    "log_aggregation_interval": 600,
    "log_group_id": "0139393c-eeb2-49f0-bbd4-c5faec6b1497",
    "log_store_type": "LTS",
    "log_stream_id": "d22c3b44-2f71-470f-83f3-96a8af6956ad",
    "name": "flow_log",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "6f83b848-8331-4271-ac0c-ef94b7686402",
    "resource_type": "attachment",
    "state": "available",
    "updated_at": "2022-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
