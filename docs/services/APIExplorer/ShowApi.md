# ShowApi

根据产品短名、api名及regionId获取API的详情信息

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v3/apis/detail`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --group_id
    optional    string    query    分组的id（租户侧API调试场景场景下才使用）
  --id
    optional    string    query    api的id（租户侧API调试场景场景下才使用）
  --info_version
    optional    string    query    yaml的版本信息，用来标记当前api对应的版本
  --instance_id
    optional    string    query    罗马实例id（租户侧API调试场景场景下才使用）
  --name
    optional    string    query    api英文名
  --productshort
    optional    string    query    产品短名
  --project_name
    optional    string    query    项目名称（租户侧Apic调试场景下才使用，字段不为空代表当前切换子项目，为空代表没有切换）
  --region_id
    optional    string    query    regionId
```

## 请求示例

1. 执行 `hcloud APIExplorer ShowApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ShowApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "group_id": "value",
    "id": "value",
    "info_version": "value",
    "instance_id": "value",
    "name": "value",
    "productshort": "value",
    "project_name": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud APIExplorer ShowApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    uuid
  name
    string    接口名
  summary
    string    中文名称
  tags
    string    yaml中的tags
  productshort
    string    产品的简称
  region_id
    string    内部regionid
  group_id
    string    apig的分组id
  online_cli
    boolean    所属云服务的API是否已经在HWCloudCli上开放使用
  paths
    object    yaml中的path部分
  definitions
    object    yaml中该接口需要的definitions部分
  version
    string    openapi的版本号
  components
    object    yaml中该接口需要的components部分+openapi3.0.1的parameters部分
  consumes
    object    yaml中该接口需要的consumes部分
  parameters
    object    yaml中该接口需要的parameters部分(openapi2.0)
  schemes.[N]
    array<string>    yaml接口的协议
  host
    string    yaml的host
  base_path
    string    yaml的basepath部分
  roma_info.application_id
    string    应用id
  info_version
    string    info中的version字段
  is_multiple_version
    boolean    是否多版本的标识
  description
    string    接口的描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "base_path": "/APIExplorer",
  "consumes": "[\"application/json;charset=UTF-8\"]",
  "definitions": {},
  "group_id": "ce7d79b132d04b1c8b0d4fee649cbd46",
  "host": "test.inhuawei.com",
  "id": "043398e4b58f497ebb2beaf8b91c9f28",
  "name": "NovaDeleteMetadataItem",
  "online_cli": true,
  "parameters": {},
  "paths": {
    "/v2.1/{project_id}/servers/{server_id}/metadata/{key}": {
      "delete": {
        "consumes": [],
        "deprecated": false,
        "description": "删除云服务器指定元数据。",
        "operationId": "NovaDeleteMetadataItem",
        "parameters": [
          {
            "description": "待删除的云服务器metadata键值。",
            "in": "path",
            "name": "key",
            "required": true,
            "type": "string",
            "x-example": "key1",
            "x-order": 2
          },
          {
            "description": "项目ID。",
            "in": "path",
            "name": "project_id",
            "required": true,
            "type": "string",
            "x-example": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
            "x-order": 3
          },
          {
            "description": "云服务器ID。",
            "in": "path",
            "name": "server_id",
            "required": true,
            "type": "string",
            "x-example": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
            "x-order": 4
          },
          {
            "description": "用户Token。\n\n通过调用IAM服务获取用户Token接口获取(响应消息头中X-Subject-Token的值)。",
            "in": "header",
            "name": "X-Auth-Token",
            "required": true,
            "type": "string",
            "x-example": "MIIDkgYJKoZIhvcNAQcCoIIDgzCCXXXXXX...",
            "x-order": 1
          }
        ],
        "produces": [],
        "responses": {
          "204": {
            "description": "No Content"
          }
        },
        "summary": "删除云服务器指定元数据",
        "tags": [
          "元数据管理"
        ],
        "x-api_level": "1",
        "x-apiexplorer-hide": "false",
        "x-apigateway-auth-type": "IAM",
        "x-apigateway-match-mode": "NORMAL",
        "x-apigateway-request-type": "public",
        "x-call_frequency": "medium",
        "x-constraint": "云服务器状态(云服务器的OS-EXT-STS:vm_state属性)必须是active,stopped,paused或者suspended。",
        "x-ctc": "Y",
        "x-first_open_time": "2018-3-30",
        "x-flow_control_group": "ecs_DeleteMetaItem",
        "x-hc": "Y",
        "x-hk": "Y",
        "x-hybridcloud": "true",
        "x-in_cli": "nova meta",
        "x-is_calling": "Y",
        "x-is_registered": "Y",
        "x-multi_tenant_flow_time": "1",
        "x-multi_tenant_flow_value": "2000",
        "x-name": "删除云服务器指定元数据",
        "x-obc": "Y",
        "x-order": 56,
        "x-otc": "Y",
        "x-registered_to": "apicom",
        "x-request-examples-1": "DELETE https://{endpoint}/v2.1/{project_id}/servers/{server_id}/metadata/{key}",
        "x-request-examples-description-1": "",
        "x-request-examples-text-1": "DELETE https://{endpoint}/v2.1/{project_id}/servers/{server_id}/metadata/{key}",
        "x-request-examples-url-1": "",
        "x-scope": "Commercial",
        "x-source": "Native",
        "x-tenant_flow_time": "1",
        "x-tenant_flow_value": "1000",
        "x-timeout": "60s",
        "x-tlf": "Y",
        "x-un_cli": "openstack server unset --property",
        "x-version": "v2.1"
      }
    }
  },
  "productshort": "ECS",
  "region_id": "br-iaas-odin1",
  "schemes": "[\"https\"]",
  "summary": "删除云服务器指定元数据",
  "tags": "元数据管理",
  "version": "2.0"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
