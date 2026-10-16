# ListUserProjects

查询用户关联的资源空间列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://{endpoint}/rest/vdc/v3.1/users/02a360946d0c432ead6af207d4221813/projects?start=0&limit=10&rel_projects=true"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|600次/分钟|
|吞吐量|40次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.1/users/{{user_id}}/projects`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-include-enterprise-projects
    optional    string    header    是否包括仅通过EPS授权的project。
  --user_id
    required    string    path    用户id。长度：1到36个字符 。
  --filter
    optional    string    query    过滤字段。枚举值：all,group,user。默认值：all。
  --is_shared
    optional    string    query    是否支持共享，true表示支持，false表示不支持。共享VPC的管理员创建VPC和子网并给下级VDC授予访问VPC中网络的权限，当“是否支持共享VPC”选择“是”时，拥有资源空间授权的用户可以使用管理员在该资源空间创建的VPC和子网，达到跨VDC的用户使用同一VPC的能力，使网络资源合理共享，实现更加灵活方便的管理和监控。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为0到100，默认为20。
  --name
    optional    string    query    名称字段支持模糊搜索，长度：1到64个字符。
  --project_id
    optional    string    query    查询用户关联的指定的资源空间，长度：1到36个字符。
  --region_id
    optional    string    query    REGION ID，长度为1到64位。
  --region_prefix
    optional    boolean    query    是否返回以关联region为前缀的资源空间。
  --rel_projects
    optional    boolean    query    用户与资源空间的关系。
  --sort_dir
    optional    string    query    排序方向。枚举值：desc和asc。默认值：asc。
  --sort_key
    optional    string    query    排序字段。枚举值：name。默认值：name。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
  --tenant_id
    optional    string    query    VDC ID，长度为1到36位。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListUserProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUserProjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "filter": "value",
    "is_shared": "value",
    "limit": 1,
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "region_prefix": true,
    "rel_projects": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "tenant_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListUserProjects --cli-profile=profileName --cli-jsonInput=request.json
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
      "account_id": null,
      "description": "",
      "display_name": "xxxxx",
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": true,
      "iam_project_name": "project2",
      "id": "45c290a4407b4aa8b07a3dbcc6548288",
      "is_shared": "false",
      "level": 1,
      "name": "project2",
      "regions": [
        {
          "region_id": "local-fm",
          "region_name": {
            "en_us": "local-fm",
            "zh_cn": "local-fm_109"
          },
          "region_status": "normal"
        }
      ],
      "role_id": null,
      "role_name": null,
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
