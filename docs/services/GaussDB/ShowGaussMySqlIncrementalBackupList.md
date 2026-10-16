# ShowGaussMySqlIncrementalBackupList

查询增量备份列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/incremental-backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --begin_time
    optional    string    query    查询开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    “begin_time”有值时，“end_time”必选。
  --display_offsite_backup
    optional    boolean    query    **参数解释**：
    
    是否展示跨区域增量备份。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - true：展示同区域和跨区域增量备份。
    - false：仅展示同区域增量备份。
    
    **默认取值**：
    
    false。
  --end_time
    optional    string    query    查询结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”，且大于查询开始时间。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    “end_time”有值时，“begin_time”必选。
  --limit
    optional    string    query    查询记录数。默认为10，可取范围：10、20、50。
  --offset
    optional    string    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowGaussMySqlIncrementalBackupList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlIncrementalBackupList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "display_offsite_backup": true,
    "end_time": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud GaussDB ShowGaussMySqlIncrementalBackupList --cli-profile=profileName --cli-jsonInput=request.json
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
  backups.[N].begin_time
    string    备份开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  backups.[N].end_time
    string    备份结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  backups.[N].size
    number    备份大小，(单位：KB)。
  backups.[N].backup_type
    string    **参数解释**：
    
    增量备份类型。
    
    **取值范围**：
    
    - Log: 同区域增量备份。
    - OffSiteLog：跨区域增量备份。
  backups.[N].instance_id
    string    实例ID。
  total_count
    integer    备份文件的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "begin_time": "2022-07-07T12:41:14+0800",
      "end_time": "2022-07-08T12:45:14+0800",
      "id": "f0d2aea28d26t4848b8c84ed3fea1822fbr07",
      "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
      "name": "GaussDBforMySQL--20230728181555006",
      "size": 0.109375
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
