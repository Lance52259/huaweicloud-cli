# ListBackups

获取备份列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --backup_id
    optional    string    query    备份ID。
  --backup_type
    optional    string    query    备份类型，取值：
      "auto"：自动全量备份
      "manual"：手动全量备份
  --begin_time
    optional    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。与end_time必须同时使用。
  --end_time
    optional    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。与begin_time必须同时使用。
  --instance_id
    optional    string    query    实例ID。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ListBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "end_time": "value",
    "instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backups.[N].id
    string    备份ID。
  backups.[N].name
    string    备份名称。
  backups.[N].description
    string    备份文件描述信息。
  backups.[N].begin_time
    string    备份开始时间，格式为"yyyy-mm-ddThh:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  backups.[N].end_time
    string    备份结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  backups.[N].status
    string    备份状态
  backups.[N].size
    number    备份大小(单位：MB)
  backups.[N].type
    string    备份类型
  backups.[N].datastore.type
    string    数据库引擎，不区分大小写，取值如下：
    
    GaussDB(for openGauss)。
  backups.[N].datastore.version
    string    数据库版本。不填时，默认为当前最新版本。
    
    GaussDB支持的版本参考[查询数据库引擎的版本](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=GaussDBforopenGauss&api=ListDatastores)。
  backups.[N].instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  total_count
    integer    备份文件的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "associated_with_ddm": false,
      "begin_time": "2018-08-06T12:41:14+0800",
      "databases": [
        {
          "name": "user01"
        },
        {
          "name": "user02"
        }
      ],
      "datastore": {
        "type": "GaussDB(for openGauss)",
        "version": "2014_WEB"
      },
      "end_time": "2018-08-06T12:43:14+0800",
      "id ": "43e4feaab48f11e89039fa163ebaa7e4br04",
      "instance_id": "a48e43ff268f4c0e879652d65e63d0fbin04",
      "name": "xxxx.xxx",
      "size": 2803,
      "status": "COMPLETED",
      "type": "manual"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
