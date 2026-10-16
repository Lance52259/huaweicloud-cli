# ShowSecurityNoMaskingTableResult

查询未进行静态脱敏任务的表信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/diagnose/masking-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --diagnose_id
    required    string    query    诊断任务id，通过调用查询数据权限控制模块诊断结果接口获取。
  --cluster_name
    optional    string    query    集群名称
  --database
    optional    string    query    数据库名称
  --datasource_type
    optional    string    query    数据源类型,HIVE
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database": "value",
    "datasource_type": "value",
    "diagnose_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio ShowSecurityNoMaskingTableResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    表总数
  tables.[N].id
    string    详情uuid
  tables.[N].project_id
    string    项目ID
  tables.[N].task_id
    string    诊断任务id
  tables.[N].datasource_type
    string    数据源类型
  tables.[N].cluster_name
    string    集群名称
  tables.[N].database
    string    数据库名称
  tables.[N].schema
    string    schema名称
  tables.[N].table
    string    表名称
  tables.[N].remark
    string    详情评价
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tables": [
    {
      "cluster_name": "dws",
      "database": "test1",
      "datasource_type": "DWS",
      "id": "02520cbff97c58ed963844bf5590bded",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "remark": "remark",
      "schema": "public",
      "table": "table",
      "task_id": "eb0e436378924a05878029e0b153a257"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
