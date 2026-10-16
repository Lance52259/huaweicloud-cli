# ListResourceCopies

查询副本列表

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/copies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --copy_id
    optional    string    query    备份ID
  --copy_type
    optional    string    query    备份类型:backup-备份, replication-复制
  --end_time
    optional    string    query    查询结束时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --limit
    optional    integer    query    返回的最大数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页。
  --region_id
    optional    string    query    区域ID
  --resource_id
    optional    string    query    资源ID
  --resource_type
    optional    string    query    资源类型
  --start_time
    optional    string    query    查询开始时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --vault_id
    optional    string    query    CBR存储库ID
```

## 请求示例

1. 执行 `hcloud BCC ListResourceCopies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC ListResourceCopies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "copy_id": "value",
    "copy_type": "value",
    "end_time": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "start_time": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud BCC ListResourceCopies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    副本总数
  copies.[N].id
    string    副本ID
  copies.[N].copy_id
    string    源服务的备份ID
  copies.[N].copy_name
    string    副本名称
  copies.[N].copy_type
    string    备份类型
  copies.[N].region_id
    string    区域ID
  copies.[N].az_id
    string    可用区ID
  copies.[N].project_id
    string    项目ID
  copies.[N].project_name
    string    项目名称
  copies.[N].ep_id
    string    企业项目ID
  copies.[N].ep_name
    string    企业项目名称
  copies.[N].status
    string    副本当前状态
  copies.[N].begin_time
    string    备份开始时间
  copies.[N].end_time
    string    备份结束时间
  copies.[N].vault_id
    string    CBR存储库ID
  copies.[N].vault_name
    string    CBR存储库名称
  copies.[N].resource_id
    string    资源ID
  copies.[N].resource_name
    string    资源名称
  next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "copies": [
    {
      "az_id": "region-xx-7a",
      "begin_time": "2025-03-01T00:00:00Z",
      "copy_id": "02dadff2-cc0d-458e-bb4a-1ff9d88414f1",
      "copy_name": "autobk_bc2b",
      "copy_type": "backup",
      "end_time": "2025-03-01T00:01:00Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "682855c29909751b75a7f629",
      "project_id": "1d9c62d1534b4f7394e4a0a363560826",
      "project_name": "region-xx-7",
      "region_id": "region-xx-7",
      "resource_id": "1a6b0eae4f7f4ccfa479ca32b9381fe9in14",
      "resource_name": "gauss-73ff",
      "status": "normal",
      "vault_id": "037ac31c-cc58-4fdd-9695-50b1ed4c2590",
      "vault_name": "xzl_wushan_434"
    }
  ],
  "count": 10,
  "next_marker": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
