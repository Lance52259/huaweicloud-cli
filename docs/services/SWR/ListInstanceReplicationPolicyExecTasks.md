# ListInstanceReplicationPolicyExecTasks

获取镜像同步策略执行任务的镜像列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/replication/executions/{{execution_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    integer    path    同步策略执行记录ID
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. 执行 `hcloud SWR ListInstanceReplicationPolicyExecTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceReplicationPolicyExecTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execution_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListInstanceReplicationPolicyExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    integer    任务ID
  tasks.[N].execution_id
    integer    执行任务的ID
  tasks.[N].resource_type
    string    资源类型
  tasks.[N].src_resource
    string    源资源
  tasks.[N].dst_resource
    string    目标资源
  tasks.[N].operation
    string    操作类型
  tasks.[N].job_id
    string    harbor任务ID
  tasks.[N].status
    string    状态
  tasks.[N].StatusRevision
    integer    状态修订
  tasks.[N].start_time
    string    开始时间
  tasks.[N].end_time
    string    结束时间
  total
    integer    同步策略执行记录任务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tasks": [
    {
      "StatusRevision": 1612598465,
      "end_time": "2021-02-06T08:34:46Z",
      "execution_id": 83,
      "id": 1927,
      "job_id": "3541b99f9e562586ffbf3445",
      "resource_type": "artifact",
      "src_resource": "{\"type\":\"artifact\",\"metadata\":{\"repository\":{\"name\":\"root/nats\",\"metadata\":{\"auto_scan\":\"true\",\"enable_content_trust\":\"false\",\"prevent_vul\":\"false\",\"public\":\"false\",\"retention_id\":\"2\",\"reuse_sys_cve_allowlist\":\"true\",\"severity\":\"low\"}},\"artifacts\":[{\"type\":\"IMAGE\",\"digest\":\"sha256:dec84a4fa216e59cba43e00ca3fbd5fa1fe5343f72daab7c09abf7f89e2f585b\",\"labels\":null,\"tags\":[\"1.2.0-linux\",\"1.2.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:28eb780ab00a512b20c96eff87da342cd8f6319080846352372f461211092c8a\",\"labels\":null,\"tags\":[\"1.3.0-linux\",\"1.3.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:702f5a160303e600ae1acd0db371740b2dc2804cdc23752dd1891760dd94eebe\",\"labels\":null,\"tags\":[\"1.4.0-linux\",\"1.4.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:3071c930f2851b07e76e55f49218a50a4f22a1d81e0ae1036882be2c29048ca3\",\"labels\":null,\"tags\":[\"1.4.1-linux\",\"linux\",\"1.4.1\",\"latest\"]}],\"v_tags\":null},\"registry\":null,\"extended_info\":null,\"deleted\":false,\"is_delete_tag\":false,\"override\":false}\", \"dst_resource\":\"{\"type\":\"artifact\",\"metadata\":{\"repository\":{\"name\":\"harbor0/nats\",\"metadata\":{\"auto_scan\":\"true\",\"enable_content_trust\":\"false\",\"prevent_vul\":\"false\",\"public\":\"false\",\"retention_id\":\"2\",\"reuse_sys_cve_allowlist\":\"true\",\"severity\":\"low\"}},\"artifacts\":[{\"type\":\"IMAGE\",\"digest\":\"sha256:dec84a4fa216e59cba43e00ca3fbd5fa1fe5343f72daab7c09abf7f89e2f585b\",\"labels\":null,\"tags\":[\"1.2.0-linux\",\"1.2.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:28eb780ab00a512b20c96eff87da342cd8f6319080846352372f461211092c8a\",\"labels\":null,\"tags\":[\"1.3.0-linux\",\"1.3.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:702f5a160303e600ae1acd0db371740b2dc2804cdc23752dd1891760dd94eebe\",\"labels\":null,\"tags\":[\"1.4.0-linux\",\"1.4.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:3071c930f2851b07e76e55f49218a50a4f22a1d81e0ae1036882be2c29048ca3\",\"labels\":null,\"tags\":[\"1.4.1-linux\",\"linux\",\"1.4.1\",\"latest\"]}],\"v_tags\":null},\"registry\":null,\"extended_info\":null,\"deleted\":false,\"is_delete_tag\":false,\"override\":true}\", \"operation\":\"copy",
      "start_time": "2021-02-06T08:01:06.04266Z",
      "status": "Succeed"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
