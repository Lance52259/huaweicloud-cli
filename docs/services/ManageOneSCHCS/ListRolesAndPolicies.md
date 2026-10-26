# ListRolesAndPolicies

查询系统角色、系统策略和自定义策略列表。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://access{endpoint}/rest/vdc/v3.0/OS-ROLE/roles/third-party/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|150次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/OS-ROLE/roles/third-party/roles`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    optional    string    query    租户ID，租户侧用户调用时为必填参数，管理侧用户调用时为选填参数。
  --fine_grained
    optional    boolean    query    是否支持细粒度策略，不包含云管角色。
  --is_system
    optional    string    query    is_system=true：系统角色+系统策略， is_system=false：自定义策略，不传表示查询所有。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值在0-100之间。
  --location
    optional    string    query    指定查询范围，取值为local，all或云联邦场景accountId。多个accountId用,分割。
  --scope
    optional    string    query    授权范围，取值为domain，project。
  --start
    optional    integer    query    分页查询的起始位置，取值在0-2147483647之间，默认从0开始。
  --vdc_level
    optional    integer    query    vdc层级，取值为操作人员归属的VDC层级，范围1-5。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListRolesAndPolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListRolesAndPolicies --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "domain_id": "value",
    "fine_grained": true,
    "is_system": "value",
    "limit": 1,
    "location": "value",
    "scope": "value",
    "start": 1,
    "vdc_level": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListRolesAndPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "custom_roles": [
    {
      "app_name": "SC",
      "catalog": "CUSTOMED",
      "cloud_platform": "private_cloud",
      "description": "ecs write",
      "description_cn": null,
      "display_name": "TEST3",
      "display_type": "custom_role",
      "domain_id": "9d15876f884842c282aba14e53f7959e",
      "domain_name": "domain_name",
      "flag": null,
      "id": "5538c0337fa14c5d90ac3120b9636739",
      "name": "custom_9d15876f884842c282aba14e53f7959e_2",
      "policy": {
        "Depends": [],
        "Statement": [
          {
            "Action": [
              "ecs:cloudServers:detachVolume",
              "ecs:cloudServers:attach",
              "ecs:cloudServers:delete",
              "ecs:cloudServers:reboot",
              "ecs:cloudServers:start",
              "ecs:cloudServers:stop",
              "ecs:cloudServers:rollbackSnapshot",
              "ecs:cloudServers:createSnapshot",
              "ecs:cloudServerNics:delete",
              "ecs:cloudServers:addNics",
              "ecs:cloudServers:metadataManage",
              "ecs:serverGroups:manage",
              "ecs:cloudServers:clone",
              "ecs:cloudServers:vnc",
              "ecs:cloudServers:reinstallos",
              "ecs:cloudServers:put",
              "ecs:cloudServers:create",
              "ecs:cloudServers:changeOS",
              "ecs:cloudServers:resetPassword",
              "ecs:cloudServers:resize"
            ],
            "Effect": "Allow",
            "Resource": null
          }
        ],
        "Version": "1.1"
      },
      "tag": "all",
      "type": "XA"
    }
  ],
  "system_roles": [
    {
      "app_name": "SC",
      "catalog": "BASE",
      "cloud_platform": "private_cloud",
      "description": "Tenant Guest (Exclude IAM)",
      "description_cn": "全部云服务只读权限（除IAM权限）",
      "display_name": "Tenant Guest",
      "display_type": "system_role",
      "domain_id": null,
      "domain_name": null,
      "flag": null,
      "id": "fa163e258f6fdf4a0ac2d5b47ce168dd",
      "name": "readonly",
      "policy": {
        "Depends": [],
        "Statement": [
          {
            "Action": [
              "::Get",
              "::List"
            ],
            "Effect": "Allow",
            "Resource": null
          },
          {
            "Action": [
              "identity:*"
            ],
            "Effect": "Deny",
            "Resource": null
          }
        ],
        "Version": "1.0"
      },
      "tag": "all",
      "type": "AA"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
