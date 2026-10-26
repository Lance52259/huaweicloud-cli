# CreateAomMappingRules

该接口用于创建aom日志接入lts规则

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/aom-mapping`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS CreateAomMappingRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateAomMappingRules --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS CreateAomMappingRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
