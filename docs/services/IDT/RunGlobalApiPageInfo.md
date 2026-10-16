# RunGlobalApiPageInfo

该API用于分页查询数据实体/关系实体的相关信息。

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/publicservices/rdm/basic/api/v1/api-explorer/global-api-page-info/{{entity_name}}/{{method}}/{{page_size}}/{{current_page}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    租户ID。
  --appName
    required    string    path    应用名称。
  --current_page
    required    string    path    分页查询的页数。
  --entity_name
    required    string    path    实体名称，包含数据实体和关系实体。
  --method
    required    string    path    具有查询功能的API名称。包含如下：
    
    - queryHistoryData：分页查询实体的历史版本信息。
    - find：分页查询。根据实例数据的入参，精确查询实例数据。
    - query：查询。根据对象的列表属性，查询对象。
    - select：查询指定属性数据。根据查询条件及指定属性，查询数据模型指定属性数据。
    - list：查询实体自身信息。根据查询条件，查询数据模型的基本属性信息。
    - getChildList：获取对象的子项列表。根据入参的父项ID，查询子项清单。
    - getAllVersions：获取实体的版本列表。根据主对象ID，获取全量版本以及对应版本对象的列表属性。
    
    更多API名称可在应用运行态下的“全量数据服务”中查看，具体操作请参见[查看API](https://support.huaweicloud.com/usermanual-idt/idt_usermanual_0246.html)。
  --page_size
    required    string    path    分页查询时，每页最多展示的记录数。
  --
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud IDT RunGlobalApiPageInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT RunGlobalApiPageInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "appName": "value",
    "current_page": "value",
    "entity_name": "value",
    "method": "value",
    "page_size": "value"
  }
}
```

```bash
hcloud IDT RunGlobalApiPageInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].result
    string    Result Sample
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "className": "Test021301",
      "createTime": "2023-04-12T11:07:14.000+0000",
      "creator": "DME_Developer",
      "description": "desc",
      "id": "487700390251339776",
      "kiaguid": null,
      "lastUpdateTime": "2023-04-12T11:07:14.000+0000",
      "modifier": "DME_Developer",
      "name": "name",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Test021301",
      "rdmVersion": 1,
      "securityLevel": "internal",
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2022-12-07T08:49:44.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2022-12-07T08:49:44.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      }
    },
    {
      "className": "Test021301",
      "createTime": "2023-04-07T06:56:48.000+0000",
      "creator": "string",
      "description": "string",
      "id": "0",
      "kiaguid": "string",
      "lastUpdateTime": "2023-04-07T06:56:48.000+0000",
      "modifier": "string",
      "name": "apitestmert",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Test021301",
      "rdmVersion": 1,
      "securityLevel": "internal",
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2022-12-07T08:49:44.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2022-12-07T08:49:44.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      }
    },
    {
      "className": "Test021301",
      "createTime": "2023-04-06T06:16:17.000+0000",
      "creator": "DME_Developer",
      "description": null,
      "id": "485452844632117248",
      "kiaguid": null,
      "lastUpdateTime": "2023-04-06T06:16:17.000+0000",
      "modifier": "DME_Developer",
      "name": "mert",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Test021301",
      "rdmVersion": 1,
      "securityLevel": "internal",
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2022-12-07T08:49:44.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2022-12-07T08:49:44.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      }
    },
    {
      "className": "Test021301",
      "createTime": "2023-02-15T07:12:57.000+0000",
      "creator": "DME_Tester",
      "description": "dfsger",
      "id": "467347708164710400",
      "kiaguid": null,
      "lastUpdateTime": "2023-02-15T07:12:57.000+0000",
      "modifier": "DME_Tester",
      "name": null,
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Test021301",
      "rdmVersion": 1,
      "securityLevel": "internal",
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2022-12-07T08:49:44.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2022-12-07T08:49:44.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      }
    }
  ],
  "errors": [],
  "pageInfo": {
    "curPage": 1,
    "pageSize": 20,
    "totalPages": 0,
    "totalRows": 0
  },
  "result": "SUCCESS"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
