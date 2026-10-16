# ListInstanceBackupSummary

获取实例备份概览列表

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/backups/summary`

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
  --engine
    optional    string    query    **参数解释**：
    
    引擎类型。只支持筛选RDS for MySQL,RDS for MariaDB, TaurusDB标准版引擎
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - mysql
    - mariadb
    - taurusdb
    
    **默认取值**：
    
    不涉及。
  --instance_id
    optional    string    query    **参数解释**：
    
    实例ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --instance_name
    optional    string    query    **参数解释**：
    
    实例名称。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    默认为10，不能为负数，最小值为1，最大值为50。
    
    **默认取值**：
    
    10。
  --offset
    optional    integer    query    **参数解释**：
    
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    
    **约束限制**：
    
    必须为数字，不能为负数。
    
    **取值范围**：
    
    大于等于0的整数。
    
    **默认取值**：
    
    0。
  --order_field
    optional    string    query    **参数解释**：
    
    排序字段。
    根据指定字段排序查询结果。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - backup_used_space:根据备份数据总量排序
    - obs ：根据日志备份用量排序
    
    **默认取值**：
    
    不涉及。
  --order_rule
    optional    string    query    **参数解释**：
    
    排序规则。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - ASC ： 根据排序字段升序
    - DESC ：根据排序字段降序
    
    **默认取值**：
    
    DESC
```

## 请求示例

1. 执行 `hcloud RDS ListInstanceBackupSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstanceBackupSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "engine": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "order_field": "value",
    "order_rule": "value"
  }
}
```

```bash
hcloud RDS ListInstanceBackupSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "infos": [
    {
      "backup_used_space": 2308.01,
      "datastore": {
        "type": "mysql",
        "version": "8.0.41"
      },
      "instance_id": "3c96029500994cba823e3e9faa557c03in01",
      "name": "rds-test",
      "space": {
        "auditlog": 0,
        "cbr_snapshot": 0,
        "db": 100,
        "log": 200,
        "obs": 0.01,
        "obs_free": 100,
        "snapshot": 2308,
        "snapshot_free": 300
      }
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
