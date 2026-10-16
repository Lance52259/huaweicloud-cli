# ListVDCProjectsWithMultiRegions

查询指定VDC中的资源空间集合。

curl命令调用示例:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.1/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/projects"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|50次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --inherit
    optional    boolean    query    是否查询VDC下所有可见VDC关联的资源空间。
  --is_shared
    optional    string    query    是否支持共享，true表示支持，false表示不支持。共享VPC的管理员创建VPC和子网并给下级VDC授予访问VPC中网络的权限，当“是否支持共享VPC”选择“是”时，拥有资源空间授权的用户可以使用管理员在该资源空间创建的VPC和子网，达到跨VDC的用户使用同一VPC的能力，使网络资源合理共享，实现更加灵活方便的管理和监控。
  --limit
    optional    string    query    分页查询每页数量，取值范围0-1000。
  --name
    optional    string    query    模糊搜索所使用的名称字段，长度在1-64之间。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段，只支持名称排序。
  --start
    optional    string    query    分页查询起始索引，取值范围0-2147483647。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "inherit": true,
    "is_shared": "value",
    "limit": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListVDCProjectsWithMultiRegions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "projects": [
    {
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": "",
      "display_name": "cn-global-137_803",
      "domain_id": "c7e1d0f7eba14b8bbe67e7dec470eb90",
      "enabled": true,
      "id": "8c91293f24104f17bf7413bf5ec86c74",
      "is_shared": false,
      "name": "cn-global-137_803",
      "regions": [
        {
          "region_id": "cn-global-137",
          "region_name": {
            "en_us": "xxxxx",
            "zh_cn": "xxxxx"
          },
          "region_status": "normal",
          "region_type": null
        }
      ],
      "tenant_id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "tenant_name": "xxxx"
    },
    {
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": "",
      "display_name": "cn-global-137_nh_p1",
      "domain_id": "c7e1d0f7eba14b8bbe67e7dec470eb90",
      "enabled": true,
      "id": "25fade05f4f14b7abb3d701807a98cd5",
      "is_shared": false,
      "name": "cn-global-137_nh_p1",
      "regions": [
        {
          "region_id": "cn-global-137",
          "region_name": {
            "en_us": "xxxxx",
            "zh_cn": "xxxxx"
          },
          "region_status": "normal",
          "region_type": null
        }
      ],
      "tenant_id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "tenant_name": "xxxx"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
