# CreateOrUpdateAsset

添加或修改资产

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/asset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --entity.attributes
    required    object    body    实体map Map<String, Object>
  --entity.type_name
    required    string    body    类型名称
  --entity.classifications.[N].attributes
    optional    object    body    实体map Map<String, Object>
  --entity.classifications.[N].entity_guid
    optional    string    body    guid
  --entity.classifications.[N].propagate
    optional    boolean    body    是否传播
  --entity.classifications.[N].type_name
    optional    string    body    类型名称
  --entity.classifications.[N].validity_periods.[N].end_time
    optional    string    body    结束时间
  --entity.classifications.[N].validity_periods.[N].start_time
    optional    string    body    开始时间
  --entity.classifications.[N].validity_periods.[N].time_zone
    optional    string    body    时区
  --entity.create_time
    optional    number    body    创建时间
  --entity.create_user
    optional    string    body    创建人
  --entity.display_text
    optional    string    body    展示
  --entity.guid
    optional    string    body    guid
  --entity.meanings.[N].confidence
    optional    integer    body    信任id
  --entity.meanings.[N].create_user
    optional    string    body    创建人
  --entity.meanings.[N].display_text
    optional    string    body    展示信息
  --entity.meanings.[N].expression
    optional    string    body    表达式
  --entity.meanings.[N].relation_guid
    optional    string    body    关联guid
  --entity.meanings.[N].source
    optional    string    body    来源
  --entity.meanings.[N].status
    optional    string    body    状态 枚举值：DISCOVERED、PROPOSED、IMPORTED、VALIDATED、DEPRECATED、OBSOLETE、OTHER
  --entity.meanings.[N].steward
    optional    string    body    管理员
  --entity.meanings.[N].term_guid
    optional    string    body    标签guid
  --entity.relation_ship_attributes
    optional    object    body    实体map Map<String, Object>
  --entity.status
    optional    string    body    状态 枚举值：ACTIVE、DELETED
  --entity.update_time
    optional    number    body    修改时间
  --entity.update_user
    optional    string    body    修改人
  --entity.version
    optional    integer    body    版本
  --referred_entities
    optional    object    body    关联资产map Map<String, AtlasAssetEntity>
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateOrUpdateAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateOrUpdateAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "entity": {
      "attributes": "value",
      "classifications": [
        {
          "attributes": "value",
          "entity_guid": "value",
          "propagate": true,
          "type_name": "value",
          "validity_periods": [
            {
              "end_time": "value",
              "start_time": "value",
              "time_zone": "value"
            }
          ]
        }
      ],
      "create_time": 1,
      "create_user": "value",
      "display_text": "value",
      "guid": "value",
      "meanings": [
        {
          "confidence": 1,
          "create_user": "value",
          "display_text": "value",
          "expression": "value",
          "relation_guid": "value",
          "source": "value",
          "status": "value",
          "steward": "value",
          "term_guid": "value"
        }
      ],
      "relation_ship_attributes": "value",
      "status": "value",
      "type_name": "value",
      "update_time": 1,
      "update_user": "value",
      "version": 1
    },
    "referred_entities": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateOrUpdateAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
