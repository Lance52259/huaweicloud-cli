# ShowLineageBulk

批量血缘接口，根据作业算子分页批量查询血缘。该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/lineage/bulk`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --limit
    optional    integer    query    分页参每页数量，默认值100
  --offset
    optional    integer    query    分页参数偏移量，默认值0
```

## 请求示例

```bash
hcloud DataArtsStudio ShowLineageBulk --cli-profile=profileName --project_id=value --instance=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    number    作业算子个数，批量查询根据作业算子获取血缘
  data.[N].source_guid
    string    上游血缘资产guid
  data.[N].source_qualified_name
    string    上游血缘资产Qname
  data.[N].source_type
    string    上游血缘资产类型
  data.[N].source_db
    string    上游血缘资产数据库
  data.[N].source_schema
    string    上游血缘资产逻辑库
  data.[N].source_table
    string    上游血缘资产表
  data.[N].target_guid
    string    下游血缘资产guid
  data.[N].target_qualified_name
    string    下游血缘资产Qname
  data.[N].target_type
    string    下游血缘资产类型
  data.[N].target_db
    string    下游血缘资产数据库
  data.[N].target_schema
    string    下游血缘资产逻辑库
  data.[N].target_table
    string    下游血缘资产表
  data.[N].node_guid
    string    作业算子guid
  data.[N].node_name
    string    作业算子名称
  data.[N].node_type
    string    作业算子类型
  data.[N].node_qualified_name
    string    作业算子Qname
  data.[N].workspace_id
    string    作业算子类型所属空间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "node_guid": "460abeae-aad4-4456-8c35-5ec530506ae2",
      "node_name": "DLI_SQL_6038",
      "node_qualified_name": "19431260.32e27312-223e-4333-a231-333122123124@dlf_job.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "node_type": "dli_sql_node",
      "source_db": "wk",
      "source_guid": "da431e05-804a-491f-945a-a29cfb77e635",
      "source_qualified_name": "wk.dli_01@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "source_schema": null,
      "source_table": "dli_01",
      "source_type": "dli_table_managed",
      "target_db": "wk",
      "target_guid": "f74609f6-8a65-492b-991c-ae39918c69ad",
      "target_qualified_name": "wk.dli_02@dli.0833a5737480d53b2f25c010dc1a7b88-workspace-b88c445407b24283aa949f9833a38fd8",
      "target_schema": null,
      "target_table": "dli_02",
      "target_type": "dli_table_managed",
      "workspace_id": "b88c445407b24283aa949f9833a38fd8"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
