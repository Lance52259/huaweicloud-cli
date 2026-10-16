# ListFromSCBasicResources

查询资源列表。

curl调用示例:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/resource-lifecycle/v3.0/records/basic-resource?resource_type=ecs
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/resource-lifecycle/v3.0/records/basic-resource`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --resource_type
    required    string    query    资源类型。
  --application_id
    optional    string    query    应用id。
  --cloud_infra_id
    optional    string    query    云资源池ID，1~64位。
  --enterprise_project_id
    optional    string    query    配额单元id。
  --limit
    optional    integer    query    分页条数，最大值为100。
  --region_id
    optional    string    query    区域ID。
  --resource_id
    optional    string    query    资源ID。
  --resource_name
    optional    string    query    资源名称。
  --resource_status
    optional    string    query    资源的状态。
  --start
    optional    integer    query    起始分页。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "application_id": "value",
    "cloud_infra_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "region_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_status": "value",
    "resource_type": "value",
    "start": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "application_name_list": [
        "xx",
        "xxx"
      ],
      "enterprise_project_id": "",
      "enterprise_project_name": "",
      "region_id": "",
      "resource_id": "",
      "resource_name": "",
      "resource_type": "",
      "vdc_name": ""
    }
  ],
  "total": 10
}
```

## 常见错误码

该云服务暂无内置错误码数据。
