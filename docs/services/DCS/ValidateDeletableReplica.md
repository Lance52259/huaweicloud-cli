# ValidateDeletableReplica

校验集群副本是否支持删除

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/deletable-replication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DCS ValidateDeletableReplica --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  check_result
    boolean    是否有可供选择的副本组进行删除。
  available_zone
    string    可选的可用区ID列表
  replication_list.[N].replication_id
    string    副本ID
  replication_list.[N].node_id
    string    节点ID
  replication_list.[N].replication_ip
    string    副本IP
  replication_list.[N].group_id
    string    组ID
  replication_list.[N].group_name
    string    组名称
  replication_list.[N].available_zone
    string    可用区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zone": "9f1c5806706d4c1fb0eb72f0a9b18c77",
  "check_result": true,
  "replication_list": [
    {
      "available_zone": "9f1c5806706d4c1fb0eb72f0a9b18c77",
      "group_id": "cbf8deba-d69f-41b8-8556-83337d32ad40",
      "group_name": "group-2",
      "node_id": "8abf6e1e7fd3e695017fd4046bb9006b",
      "replication_id": "435a6322-0c64-4d0e-8bc2-8adefa2eca26",
      "replication_ip": "192.168.73.139:6379"
    },
    {
      "available_zone": "9f1c5806706d4c1fb0eb72f0a9b18c77",
      "group_id": "7a153688-d31d-4541-b635-191885c71e93",
      "group_name": "group-1",
      "node_id": "8abf6e1e7fd3e695017fd4046bb8006a",
      "replication_id": "193683cf-f693-4a6a-950a-20f615ed6c47",
      "replication_ip": "192.168.67.86:6379"
    },
    {
      "available_zone": "9f1c5806706d4c1fb0eb72f0a9b18c77",
      "group_id": "4f26a524-1525-4975-82fa-b2291091f9e7",
      "group_name": "group-0",
      "node_id": "8abf6e1e7fd3e695017fd4046bb40069",
      "replication_id": "ae38792f-60b7-4c8c-b1dc-175f2151f85f",
      "replication_ip": "192.168.66.157:6379"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 111400800,
  "error_msg": "Only native cluster supported."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 111500024,
  "error_msg": "Query instance error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
