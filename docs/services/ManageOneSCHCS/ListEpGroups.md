# ListEpGroups

查询企业项目关联的用户组列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/v1.0/enterprise-projects/5aa119a8-d25b-45a7-8d1b-88e127885635/groups"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects/{{enterprise_project_id}}/groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enterprise_project_id
    required    string    path    企业项目 ID。
  --domain_id
    optional    string    query    租户ID，当企业项目 ID 取 0 时必传。
  --limit
    optional    integer    query    分页查询每页数量。最小值：1，最大值：100 ，默认值：100。
  --name
    optional    string    query    用户组名称字段支持模糊搜索。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：display_name。默认值：display_name。
  --start
    optional    integer    query    分页查询起始索引。最小值：0，最大值：2147483647，默认值：0。
  --vdc_id
    optional    string    query    查询当前VDC下的企业项目关联的用户组列表。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListEpGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListEpGroups --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "enterprise_project_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListEpGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "groups": [
    {
      "create_at": 0,
      "description": "",
      "display_name": "test7292",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "id": "be073b8d84c74d61b404a4f1e04ba404",
      "name": "test7292",
      "roles": [
        {
          "app_name": "SC",
          "catalog": "BASE",
          "cloud_platform": null,
          "description": "Users assigned this permission policy can use ECS.",
          "description_cn": "拥有该权限的用户可以访问和操作ECS服务相关功能",
          "display_name": "ECS FullAccess",
          "domain_id": null,
          "domain_name": null,
          "flag": "fine_grained",
          "id": "fd9d9d45df2142b09b439def52ad0ef4",
          "name": "system_all_0",
          "policy": null,
          "tag": "all",
          "type": "XA"
        }
      ],
      "tag": "all",
      "type": "custom",
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a",
      "vdc_level": 1,
      "vdc_name": "vdc_name"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
