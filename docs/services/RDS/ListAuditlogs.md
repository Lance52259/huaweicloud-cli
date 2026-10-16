# ListAuditlogs

获取审计日志列表。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/auditlog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间，时间跨度不超过30天。
    
    其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。
  --limit
    required    integer    query    查询记录数。取值范围[1, 50]。
  --offset
    required    integer    query    索引位置，偏移量。
    
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --start_time
    required    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 请求示例

1. 执行 `hcloud RDS ListAuditlogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListAuditlogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

```bash
hcloud RDS ListAuditlogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auditlogs": [
    {
      "begin_time": "2019-11-06T09:03:34+0800",
      "end_time": "2019-11-06T10:39:15+0800",
      "id": "fa163ea0e2bet11e9d832166a2cf894c5br01",
      "name": "317156_20190916032844_eb8fe5d181ec44a2850302691541f760in01_Audit_166a2cf8-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    },
    {
      "begin_time": "2019-11-07T09:04:35+0800",
      "end_time": "2019-11-07T10:38:16+0800",
      "id": "fa163ea0e2bet11e9d832136a668094c5br01",
      "name": "317162_20190916032838_eb8fe5d181ec44a2850302691541f760in01_Audit_136a6680-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    }
  ],
  "total_record": 2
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
