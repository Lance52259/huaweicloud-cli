# CreateRolePolicy

创建策略。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https:/{endpoint}/rest/vdc/v3.0/OS-ROLE/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/vdc/v3.0/OS-ROLE/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    optional    string    query    创建策略条件, Verify means to check the body parameter。
  --domain_id
    optional    string    body    所属租户ID。创建策略时，该参数为必选参数。
  --role.app_name
    optional    string    body    来源：用以区分来源系统OC，SC，OCC
  --role.description
    optional    string    body    角色描述。
  --role.description_cn
    optional    string    body    角色中文描述。
  --role.display_name
    optional    string    body    角色展示名。
  --role.id
    optional    string    body    角色ID。
  --role.native_id
    optional    string    body    角色原始ID。
  --role.policy.Depends.[N].Catalog
    optional    string    body    第三方角色所属服务。
  --role.policy.Depends.[N].Display_name
    optional    string    body    权限名称。
  --role.policy.Statement.[N].Action.[N]
    optional    array<string>    body    action。
  --role.policy.Statement.[N].Effect
    optional    string    body    策略效果。
  --role.policy.Statement.[N].Resource
    optional    object    body    指定资源。支持List和Map类型。
  --role.policy.Version
    optional    string    body    版本信息。
  --role.tag
    optional    string    body    角色类型，用于区分SM场景中的三员管理角色
  --role.type
    optional    string    body    角色类型，"AX"在domain层展示，"XA"在project层展示。
  --role_info.app_name
    optional    string    body    来源：用以区分来源系统OC，SC，OCC
  --role_info.description
    optional    string    body    角色描述。
  --role_info.description_cn
    optional    string    body    角色中文描述。
  --role_info.display_name
    optional    string    body    角色展示名。
  --role_info.id
    optional    string    body    角色ID。
  --role_info.native_id
    optional    string    body    角色原始ID。
  --role_info.policy.Depends.[N].Catalog
    optional    string    body    第三方角色所属服务。
  --role_info.policy.Depends.[N].Display_name
    optional    string    body    权限名称。
  --role_info.policy.Statement.[N].Action.[N]
    optional    array<string>    body    action。
  --role_info.policy.Statement.[N].Effect
    optional    string    body    策略效果。
  --role_info.policy.Statement.[N].Resource
    optional    object    body    指定资源。支持List和Map类型。
  --role_info.policy.Version
    optional    string    body    版本信息。
  --role_info.tag
    optional    string    body    角色类型，用于区分SM场景中的三员管理角色
  --role_info.type
    optional    string    body    角色类型，"AX"在domain层展示，"XA"在project层展示。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateRolePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateRolePolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_id": "value",
    "role": {
      "app_name": "value",
      "description": "value",
      "description_cn": "value",
      "display_name": "value",
      "id": "value",
      "native_id": "value",
      "policy": {
        "Depends": [
          {
            "Catalog": "value",
            "Display_name": "value"
          }
        ],
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "value",
            "Resource": "value"
          }
        ],
        "Version": "value"
      },
      "tag": "value",
      "type": "value"
    },
    "role_info": {
      "app_name": "value",
      "description": "value",
      "description_cn": "value",
      "display_name": "value",
      "id": "value",
      "native_id": "value",
      "policy": {
        "Depends": [
          {
            "Catalog": "value",
            "Display_name": "value"
          }
        ],
        "Statement": [
          {
            "Action": [
              {}
            ],
            "Effect": "value",
            "Resource": "value"
          }
        ],
        "Version": "value"
      },
      "tag": "value",
      "type": "value"
    }
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateRolePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "role": {
    "app_name": "SC",
    "description": "",
    "description_cn": null,
    "display_name": "policy-test",
    "id": "9aba112969514115895ef535c515811a",
    "native_id": null,
    "policy": {
      "Depends": [],
      "Statement": [
        {
          "Action": [
            "moscapp:system:console",
            "moscapp:organization-vdc:console",
            "moscapp:organization-vdc:list"
          ],
          "Effect": "Allow",
          "Resource": null
        }
      ],
      "Version": "1.1"
    },
    "tag": "all",
    "type": "AX"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
