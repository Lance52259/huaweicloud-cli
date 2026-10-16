# CreateAomMappingRules

该接口用于创建aom日志接入lts规则

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/aom-mapping`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --isBatch
    required    boolean    query    是否开启自动映射
  --project_id
    required    string    body    项目id
  --rule_info.cluster_id
    required    string    body    集群id
  --rule_info.cluster_name
    required    string    body    集群名称
  --rule_info.deployments.[N]
    required    array<string>    body    工作负载
  --rule_info.files.[N].file_name
    required    string    body    路径名
  --rule_info.files.[N].log_stream_info.target_log_group_id
    required    string    body    日志组id
  --rule_info.files.[N].log_stream_info.target_log_group_name
    required    string    body    目标日志组名称。
  --rule_info.files.[N].log_stream_info.target_log_stream_id
    required    string    body    日志流id
  --rule_info.files.[N].log_stream_info.target_log_stream_name
    required    string    body    目标日志组名称。
  --rule_info.namespace
    required    string    body    命名空间
  --rule_name
    required    string    body    接入规则名称
  --rule_id
    optional    string    body    接入规则id
  --rule_info.container_name
    optional    string    body    容器名称
  --rule_info.deployments_prefix
    optional    string    body    日志流前缀
```

## 请求示例

1. 执行 `hcloud LTS CreateAomMappingRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateAomMappingRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "project_id": "value",
    "rule_id": "value",
    "rule_info": {
      "cluster_id": "value",
      "cluster_name": "value",
      "container_name": "value",
      "deployments": [
        {}
      ],
      "deployments_prefix": "value",
      "files": [
        {
          "file_name": "value",
          "log_stream_info": {
            "target_log_group_id": "value",
            "target_log_group_name": "value",
            "target_log_stream_id": "value",
            "target_log_stream_name": "value"
          }
        }
      ],
      "namespace": "value"
    },
    "rule_name": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "isBatch": true
  }
}
```

```bash
hcloud LTS CreateAomMappingRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目id
  rule_id
    string    接入规则id
  rule_info
    object    接入规则详情
  rule_info.cluster_id
    string    集群id
  rule_info.cluster_name
    string    集群名称
  rule_info.container_name
    string    容器名称
  rule_info.deployments
    array    工作负载
  rule_info.deployments_prefix
    string    日志流前缀
  rule_info.files
    array    接入规则详情
  rule_info.files.file_name
    string    路径名
  rule_info.files.log_stream_info
    object    接入规则详情
  rule_info.files.log_stream_info.target_log_group_id
    string    日志组id
  rule_info.files.log_stream_info.target_log_group_name
    string    目标日志组名称。
  rule_info.files.log_stream_info.target_log_stream_id
    string    日志流id
  rule_info.files.log_stream_info.target_log_stream_name
    string    目标日志组名称。
  rule_info.namespace
    string    命名空间
  rule_name
    string    接入规则名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "project_id": "string",
    "rule_id": "string",
    "rule_info": {
      "cluster_id": "string",
      "cluster_name": "string",
      "container_name": "string",
      "deployments": [
        "string"
      ],
      "deployments_prefix": "string",
      "files": [
        {
          "file_name": "string",
          "log_stream_info": {
            "target_log_group_id": "string",
            "target_log_group_name": "string",
            "target_log_stream_id": "string",
            "target_log_stream_name": "string"
          }
        }
      ],
      "namespace": "string"
    },
    "rule_name": "string"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "applications/json": {
    "error_code": "LTS.0742",
    "error_msg": "AOM mapping rule log group id does not exsit"
  }
}
```
### 错误响应示例（HTTP 401）

```json
{
  "applications/json": {
    "error_code": "LTS.0414",
    "error_msg": "Invalid token"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "applications/json": {
    "error_code": "LTS.0003",
    "error_msg": "parse_token_failed"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "applications/json": {
    "error_code": "LTS.0202",
    "error_msg": "Failed to query lts struct log"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
