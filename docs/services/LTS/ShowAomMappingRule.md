# ShowAomMappingRule

该接口用于查询单个aom日志接入lts

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/lts/aom-mapping/{{rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_id
    required    string    path    接入规则ID
```

## 请求示例

```bash
hcloud LTS ShowAomMappingRule --cli-profile=profileName --project_id=value --rule_id=value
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
  "error_code": "SVCSTG.ALS.200203",
  "error_msg": "add or update exception"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LTS.0414",
  "error_msg": "Invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "LTS.0003",
  "error_msg": "parse_token_failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
