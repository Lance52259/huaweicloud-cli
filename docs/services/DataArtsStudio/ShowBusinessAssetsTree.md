# ShowBusinessAssetsTree

逐级查询业务资产目录树,包含数据规范同步过来的业务对象和逻辑实体。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/business-assets/tree/subnode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)
  --guid
    optional    string    query    资产guid，未填充时查询LV1级别业务资产,获取方法请参见[数据开发作业ID](dataartsstudio_02_0351.xml)
```

## 请求示例

```bash
hcloud DataArtsStudio ShowBusinessAssetsTree --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  business_catalog_guid
    string    业务资产guid
  business_catalog_name
    string    业务资产名称
  business_catalog_name_eng
    string    业务资产英文名称
  level
    string    业务资产级别
  qualified_name
    string    业务资产级唯一限定名称
  ordinal
    integer    序数
  logic_entity_nodes.[N].logic_entity_guid
    string    业务资产guid
  logic_entity_nodes.[N].logic_entity_name
    string    业务资产名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "business_catalog_guid": "5ae65812-d0a6-43a7-876a-c43561e92f3b",
  "business_catalog_name": "ZTY",
  "business_catalog_name_eng": "ZTY",
  "child_nodes": [
    {
      "business_catalog_guid": "9b5cab1f-be30-47f9-9138-4427e808daa3",
      "business_catalog_name": "zty_l2",
      "business_catalog_name_eng": "zty_l2",
      "child_nodes": [],
      "level": "L2",
      "logic_entity_nodes": [],
      "ordinal": 1,
      "qualified_name": "ZTY.zty_l2@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87"
    }
  ],
  "level": "L1",
  "logic_entity_nodes": [
    {
      "logic_entity_guid": "b8ef87fb-e190-4c10-815e-9b43dae366b2",
      "logic_entity_name": "luojiyi"
    }
  ],
  "ordinal": 470,
  "qualified_name": "ZTY@Business.0833a5737480d53b2f25c010dc1a7b88-workspace-1b59d3c777ad4d619b89eeac4f3cce87"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
