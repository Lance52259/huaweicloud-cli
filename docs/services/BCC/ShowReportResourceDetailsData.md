# ShowReportResourceDetailsData

查询指定租户下的指定报告的详情类数据

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/reports/{{report_id}}/resource-details-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --report_id
    required    string    path    报告ID
  --limit
    optional    integer    query    单次查询的条数限制,取值范围(0,100]，默认值为10，用于限制结果数据条数。
  --marker
    optional    string    query    请求游标
```

## 请求示例

1. 执行 `hcloud BCC ShowReportResourceDetailsData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ShowReportResourceDetailsData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "report_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud BCC ShowReportResourceDetailsData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    本次分页查询响应的数据条数
  next_marker
    string    下一次分页查询的游标
  resources.[N].resource_id
    string    资源ID
  resources.[N].resource_name
    string    资源名称
  resources.[N].provider
    string    资源类型
  resources.[N].resource_level_name
    string    资源等级名称
  resources.[N].critical_level
    string    重要程度
  resources.[N].config_protection
    boolean    是否配置保护
  resources.[N].backup_compliance
    string    备份合规性
  resources.[N].local_vault_name
    string    本地备份存储库名称
  resources.[N].remote_vault_name
    string    异地备份存储库名称
  resources.[N].region_id
    string    资源归属区域
  resources.[N].create_time
    string    资源创建时间
  resources.[N].last_inventory_time
    string    上次盘点时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next_marker": "string",
  "resources": [
    {
      "backup_compliance": "string",
      "config_protection": true,
      "create_time": "string",
      "critical_level": "string",
      "last_inventory_time": "string",
      "local_vault_name": "string",
      "provider": "string",
      "region_id": "string",
      "remote_vault_name": "string",
      "resource_id": "string",
      "resource_level_name": "string",
      "resource_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
