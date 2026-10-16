# ListOffSiteInstances

查询跨区域备份实例列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/backups/offsite-backup-instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言
  --limit
    optional    Integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    Integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud RDS ListOffSiteInstances --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "offsite_backup_instance": [
    {
      "datastore": {
        "type": "MySQL",
        "version": "5.7"
      },
      "destination_project_id": "0503fd7f7580d3262fc5c001170fbab9",
      "destination_region": "cn-guangzhou-1",
      "id": "ed7cc6166ec24360a5ed5c5c9c2ed726in01",
      "keep_days": 7,
      "name": "mysql-0820-022709-01",
      "source_project_id": "ba1f7fc8-3307-42a7-aa6f-42c8b9b8f85c",
      "source_region": "cn-xianhz-1"
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
