# ShowDataStoreFlavorDetail

查询指定引擎支持的规格。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/datastore/{{datastore_id}}/flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --datastore_id
    required    string    path    **参数解释**：
    引擎类型id。
    **约束限制**：
    不涉及
    **取值范围**：
    Elasticsearch：cf7e2c8f-096c-4fcf-b174-1ebe060679fb。
    Opensearch：07ec9f86-ec2f-49e7-8913-373003aedf32。
    Logstash: 575276bb-87e5-4e18-8e1e-e748d8ad3a06。
    **默认取值**：
    不涉及
  --datastore_version_id
    optional    string    query    **参数解释**：
    引擎类型id。
    **约束限制**：
    不涉及
    **取值范围**：
    Elasticsearch 7.10.2：01f53413-0a58-4b0c-848a-f625846bae23。
    Opensearch 2.19.0：11a9df5c-711f-496c-866d-a4521c179671。
    Logstash 7.10.0: f5609cf0-3514-49ef-87db-a3df2858a46f。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CSS ShowDataStoreFlavorDetail/v1 --cli-profile=profileName --project_id=value --datastore_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    引擎类型id。
    **取值范围**：
    不涉及
  dbname
    string    **参数解释**：
    引擎名称。
    **取值范围**：
    不涉及
  versions.[N].id
    string    **参数解释**：
    版本id。
    **取值范围**：
    不涉及
  versions.[N].name
    string    **参数解释**：
    版本名称。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].cpu
    integer    **参数解释**：
    实例的CPU核数。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].ram
    integer    **参数解释**：
    实例的内存大小。单位GB。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].name
    string    **参数解释**：
    规格名称。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].region
    string    **参数解释**：
    节点规格支持的Region。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].typename
    string    **参数解释**：
    节点类型名称。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].diskrange
    string    **参数解释**：
    实例的硬盘容量范围，单位GB。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].condOperationStatus
    string    **参数解释**：
    此参数是Region级配置，某个AZ没有在condOperationAz参数中配置时默认使用此参数的取值。
    **取值范围**：
      - normal：正常商用。
      - sellout：售罄。
  versions.[N].flavors.[N].condOperationAz
    string    **参数解释**：
    此参数是AZ级配置，某个AZ没有在此参数中配置时默认使用condOperationAz参数的取值。此参数的配置格式“az(xx)”。()内为某个AZ的flavor状态，()内必须要填有状态，不填为无效配置。状态的取值范围与condOperationStatus参数相同。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].localdisk
    string    **参数解释**：
    是否本地盘。
    **取值范围**：
    - true：本地盘。
    - false：非本地盘。
  versions.[N].flavors.[N].flavorTypeCn
    string    **参数解释**：
    中文规格分类。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].flavorTypeEn
    string    **参数解释**：
    英文规格分类。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].edge
    boolean    **参数解释**：
    是否边缘区规格。
    **取值范围**：
    - true：边缘区专属规格。
    - false：通用规格。
  versions.[N].flavors.[N].str_id
    string    **参数解释**：
    规格id。
    **取值范围**：
    不涉及
  versions.[N].flavors.[N].isAllowHttps
    boolean    **参数解释**：
    节点类型是否支持HTTPS协议访问。
    **取值范围**：
    不涉及
  modelList.totalSize
    integer    **参数解释**：
    模型数量
    **取值范围**：
    不涉及
  modelList.models.[N].id
    string    **参数解释**：
    模型id
    **取值范围**：
    不涉及
  modelList.models.[N].name
    string    **参数解释**：
    模型名字
    **取值范围**：
    不涉及
  modelList.models.[N].datastore_type
    string    **参数解释**：
    模型类型
    **取值范围**：
    不涉及
  modelList.models.[N].datastore_version
    string    **参数解释**：
    模型版本
    **取值范围**：
    不涉及
  modelList.models.[N].is_text_model
    string    **参数解释**：
    是否是文本模型
    **取值范围**：
    不涉及
  modelList.models.[N].model_version_id
    string    **参数解释**：
    模型版本id
    **取值范围**：
    不涉及
  modelList.models.[N].desc
    string    **参数解释**：
    模型描述
    **取值范围**：
    不涉及
  modelList.models.[N].language
    string    **参数解释**：
    模型语言
    **取值范围**：
    不涉及
  modelList.models.[N].arch_type
    string    **参数解释**：
    模型规格
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dbname": "string",
  "id": "string",
  "modelList": {
    "models": [
      {
        "arch_type": "string",
        "datastore_type": "application-server",
        "datastore_version": "search-plan",
        "desc": "search-plan模型的最新镜像，2028年08月06日测试发布。",
        "id": "6d49f59e-41d9-47de-a3b3-ccae144e0b5e",
        "is_text_model": "string",
        "language": "chinese",
        "model_version_id": "string",
        "name": "search_plan_27.2.T1_0806"
      }
    ],
    "totalSize": 1
  },
  "versions": [
    {
      "flavors": [
        {
          "condOperationAz": "string",
          "condOperationStatus": "string",
          "cpu": 0,
          "diskrange": "string",
          "edge": true,
          "flavorTypeCn": "string",
          "flavorTypeEn": "string",
          "isAllowHttps": true,
          "localdisk": "string",
          "name": "string",
          "ram": 0,
          "region": "string",
          "str_id": "string",
          "typename": "string"
        }
      ],
      "id": "string",
      "name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
