# ShrinkInstanceNodes

对指定的DDM实例的节点个数进行缩容。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/action/reduce`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --node_number
    required    integer    body    需要缩容的节点数量，最大值为实例节点数减1。
  --group_id
    optional    string    body    组id，指定当前进行节点扩容的组。当实例的组>1时，必填。
```

## 请求示例

```bash
hcloud DDM ShrinkInstanceNodes --cli-profile=profileName --project_id=value --instance_id=value --node_number=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceId
    string    DDM实例ID。
  instanceName
    string    DDM实例名称,仅按需实例时会返回该参数。
  jobId
    string    任务ID,仅按需实例时会返回该参数。
  orderId
    string    订单号,仅包年包月实例时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceId": "28e8841d0b9c4f6a9a30742ee60e1068in09",
  "instanceName": "BUG-ddm-fb88-test",
  "jobId": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
