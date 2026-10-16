# ListApis

获取指定产品的API列表，或者根据api中英文名模糊匹配API列表，支持分页

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`GET /v2/apis`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    optional    string    query    应用id（租户侧APIC调试场景下才使用）
  --asset_id
    optional    string    query    资产id（租户侧ROMA Exchange API调试场景场景下才使用）
  --info_version
    optional    string    query    yaml的版本信息，用来标记当前api对应的版本
  --instance_id
    optional    string    query    罗马实例id（租户侧APIC调试场景下才使用）
  --is_cli_used
    optional    boolean    query    是否CLI调用api列表接口
  --is_recommend
    optional    boolean    query    查询是否推荐的api列表。推荐的API是指使用次数前五的API
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    支持api的中英文名模糊匹配，中文名来自summary字段
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询
  --productshort
    optional    string    query    产品短名
  --project_name
    optional    string    query    项目名称（租户侧Apic调试场景下才使用，字段不为空代表当前切换子项目，为空代表没有切换）
  --region_id
    optional    string    query    region的id（租户侧APIC调试场景下才使用）
  --top_number
    optional    integer    query    api使用次数排名：如果有值，表示返回使用次数排名前几的api列表
  --type
    optional    string    query    请求类型（租户侧ROMA Exchange API调试场景场景下才使用,允许值:myasset，market，mysubscription）
  --version
    optional    string    query    版本（租户侧ROMA Exchange API调试场景场景下才使用）
```

## 请求示例

1. 执行 `hcloud APIExplorer ListApis --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer ListApis --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "asset_id": "value",
    "info_version": "value",
    "instance_id": "value",
    "is_cli_used": true,
    "is_recommend": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "productshort": "value",
    "project_name": "value",
    "region_id": "value",
    "top_number": 1,
    "type": "value",
    "version": "value"
  }
}
```

```bash
hcloud APIExplorer ListApis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  apis.[N].id
    string    uuid
  apis.[N].name
    string    接口名
  apis.[N].summary
    string    中文名称
  apis.[N].tags
    string    yaml中的tags
  apis.[N].productshort
    string    产品的简称
  apis.[N].region_id
    string    内部regionid
  apis.[N].group_id
    string    apig的分组id
  apis.[N].online_cli
    boolean    所属云服务的API是否已经在HWCloudCli上开放使用
  apis.[N].paths
    object    yaml中的path部分
  apis.[N].definitions
    object    yaml中该接口需要的definitions部分
  apis.[N].version
    string    openapi的版本号
  apis.[N].components
    object    yaml中该接口需要的components部分+openapi3.0.1的parameters部分
  apis.[N].consumes
    object    yaml中该接口需要的consumes部分
  apis.[N].parameters
    object    yaml中该接口需要的parameters部分(openapi2.0)
  apis.[N].schemes.[N]
    array<string>    yaml接口的协议
  apis.[N].host
    string    yaml的host
  apis.[N].base_path
    string    yaml的basepath部分
  apis.[N].roma_info.application_id
    string    应用id
  apis.[N].info_version
    string    info中的version字段
  apis.[N].is_multiple_version
    boolean    是否多版本的标识
  apis.[N].description
    string    接口的描述
  roma_info.region_id
    string    region的id
  roma_info.instance_id
    string    罗马实例id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "description": "把磁盘挂载到弹性云服务器上。",
      "group_id": "ce7d79b132d04b1c8b0d4fee649cbd46",
      "id": "89330f459437462a85895b7d41c10971",
      "info_version": "v1",
      "is_multiple_version": false,
      "name": "AttachServerVolume",
      "productshort": "ECS",
      "region_id": "cn-north-7",
      "roma_info": {
        "application_id": "5661ab02-2dc0-4ba8-b9ff-dadb84169d7a"
      },
      "summary": "弹性云服务器挂载磁盘",
      "tags": "磁盘管理"
    },
    {
      "description": "批量重置弹性云服务器管理帐号(root用户或Administrator用户)的密码。",
      "group_id": "ce7d79b132d04b1c8b0d4fee649cbd46",
      "id": "4f6537349ab94f6da8e747af4cd0fe39",
      "info_version": "v1",
      "is_multiple_version": false,
      "name": "BatchResetServersPassword",
      "productshort": "ECS",
      "region_id": "cn-north-7",
      "roma_info": {
        "application_id": "5661ab02-2dc0-4ba8-b9ff-dadb84169d7a"
      },
      "summary": "批量重置弹性云服务器密码",
      "tags": "批量操作"
    }
  ],
  "count": 2,
  "roma_info": {
    "instance_id": "42d6d768-8eb0-4da0-854d-1fff25069f93",
    "region_id": "cn-north-9"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
