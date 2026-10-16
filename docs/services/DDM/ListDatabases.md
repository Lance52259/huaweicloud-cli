# ListDatabases

查询DDM逻辑库列表。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/databases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListDatabases --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].name
    string    逻辑库名称。
  databases.[N].shard_mode
    string    逻辑库的工作模式。
    
    - cluster表示逻辑库是拆分模式。
    - single表示逻辑库是非拆分模式。
  databases.[N].shard_number
    integer    同一种工作模式下逻辑库分片的数量。
  databases.[N].status
    string    逻辑库状态。
  databases.[N].created
    integer    逻辑库的创建时间。
  databases.[N].used_rds.[N].id
    string    关联RDS节点ID。
  databases.[N].used_rds.[N].name
    string    关联RDS名称
  databases.[N].used_rds.[N].status
    string    关联RDS状态。
  databases.[N].used_rds.[N].error_msg
    string    响应信息，若无异常信息则不返回该参数。
  databases.[N].shard_unit
    integer    单个RDS上的逻辑库分片数。
  total
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "created": 1642063713625,
      "name": "mytestdb170",
      "shard_mode": "cluster",
      "shard_number": 8,
      "shard_unit": 8,
      "status": "RUNNING",
      "used_rds": [
        {
          "id": "c6f68fed9e74478c8679479a07d7d568in01",
          "name": "rds-test",
          "status": "normal"
        }
      ]
    }
  ],
  "total": 172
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
