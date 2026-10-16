# ListGroupRoles

查询用户组权限。

curl命令调用示例:

```

curl -v -H "Content-Type:application/json" -X GET
"https://ip:port/rest/vdc/v3.2/groups/02a360946d0c432ead6af207d4221813/roles?limit=10"

```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.2/groups/{{group_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id
  --limit
    optional    integer    query    分页查询每页数量。最小值：1，最大值：1000 ，默认值：100。
  --start
    optional    integer    query    分页查询起始索引。最小值：0，最大值：2147483647 ，默认值：0。
  --type
    optional    string    query    授权类型 (GroupProject,GroupDomain,GroupVDC,GroupResource)
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListGroupRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListGroupRoles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "start": 1,
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "app_name": "SC",
      "assign_type": "GroupDomain",
      "catalog": "VDC",
      "cloud_platform": "private_cloud",
      "description": "Permission to query information about users and resource spaces as well as self-service OM data in the tenant that the user group belongs to",
      "description_cn": "具有对租户中用户、资源空间、自运维等的查询权限",
      "display_name": "VDC Readonly",
      "domain_id": null,
      "domain_name": null,
      "flag": "",
      "id": "07392ae9c2584a57bb3d61d8648c0ca9",
      "inherit": false,
      "name": "vdc_readonly",
      "policy": null,
      "projects": [],
      "tag": "all",
      "target_id": "8adb5e0ca001436eb909f80b1667f156",
      "target_name": "xxx",
      "type": "XA",
      "vdcs": []
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
