# ShowInstanceBackups

查询指定实例全量备份列表。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/backups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --filter_content
    optional    string    query    **参数解释**:
    过滤内容。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --filter_field
    optional    string    query    **参数解释**:
    过滤字段类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    name：根据备份名称进行过滤。
    **默认取值**:
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    必须为整数，不能为负数。
    
    **取值范围**：
    
    1-100。
    
    **默认取值**：
    
    100。
  --offset
    optional    string    query    **参数解释**：  
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    ≥0。
    
    **默认取值**：  
    
    0。
  --order_field
    optional    string    query    **参数解释**:
    
    根据指定字段排序。
    
    **约束限制**:
    
    不涉及。
    
    **取值范围**:
    
    - name：备份名称。
    - beginTime：备份开启时间。
    - type：备份类型。
    
    **默认取值**:
    不涉及。
  --order_rule
    optional    string    query    **参数解释**:
    排序规则。
    
    **约束限制**:
    不涉及。
    
    **取值范围**:
    - asc：升序。
    - desc：降序。
    
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowInstanceBackups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowInstanceBackups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "filter_content": "value",
    "filter_field": "value",
    "limit": "value",
    "offset": "value",
    "order_field": "value",
    "order_rule": "value"
  }
}
```

```bash
hcloud GaussDB ShowInstanceBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backups.[N].id
    string    **参数解释**：
    备份ID。
    **取值范围**：
    不涉及。
  backups.[N].description
    string    **参数解释**：
    备份描述。
    **取值范围**：
    不涉及。
  backups.[N].instance_id
    string    **参数解释**：
    实例ID。
    **取值范围**：
    不涉及。
  backups.[N].instance_name
    string    **参数解释**：
    实例名称。
    **取值范围**：
    不涉及。
  backups.[N].name
    string    **参数解释**：
    备份名称。
    **取值范围**：
    不涉及。
  backups.[N].size
    string    **参数解释**：
    备份大小。
    **取值范围**：
    不涉及。
  backups.[N].size_unit
    string    **参数解释**：
    大小单位（KB）。
    **取值范围**：
    不涉及。
  backups.[N].status
    string    **参数解释**：
    备份状态。
    **取值范围**：
    - BUILDING：备份中。
    - COMPLETED：备份完成。
    - FAILED：备份失败。
    - DELETING：备份删除中。
  backups.[N].created
    string    **参数解释**：
    创建时间。
    **取值范围**：
    不涉及。
  backups.[N].updated
    string    **参数解释**：
    更新时间。
    **取值范围**：
    不涉及。
  backups.[N].backup_type
    string    **参数解释**：
    备份类型。
    **取值范围**：
    - Db：物理备份。
    - Snapshot：快照备份。
  backups.[N].backup_level
    string    **参数解释**：
    备份级别。
    **取值范围**：
    - 1：一级备份。
    - 2：二级备份。
  backups.[N].backup_method
    string    **参数解释**：
    备份方法。
    **取值范围**：
    - Db：物理备份。
    - Snapshot：快照备份。
  backups.[N].use_detail
    string    **参数解释**：
    使用详情。
    **取值范围**：
    不涉及。
  backups.[N].time_zone
    string    **参数解释**：
    UTC时区。
    **取值范围**：
    不涉及。
  backups.[N].backup_mode
    string    **参数解释**：
    备份类型。
    **取值范围**：
    - differential：差量备份。
    - completed：全量备份。
  total_count
    string    **参数解释**：
    总备份数量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backups": [
    {
      "backup_level": "2",
      "backup_method": "Db",
      "backup_type": "Db",
      "created": "2026-01-04 17:30:30",
      "description": "每日自动备份",
      "id": "backup-001",
      "instance_id": "instance-123",
      "instance_name": "prod-db",
      "name": "daily-backup-20231101",
      "size": "74464.0",
      "size_unit": "KB",
      "status": "COMPLETED",
      "time_zone": "UTC+08:00",
      "updated": "2026-01-04 17:34:24",
      "use_detail": "生产环境备份"
    }
  ],
  "total_count": "1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
