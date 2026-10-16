# UpdateAgencyUserRoles

更新代维管理员代维关系

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|15次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/agencies/users/{{user_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --update_all_trust_domain
    required    boolean    body    是否给所有代维租户授权。
  --add_roles.[N].inherit
    optional    boolean    body    是否继承授权。
  --add_roles.[N].role_id
    optional    string    body    角色 ID。
  --add_roles.[N].target_ids.[N]
    optional    array<string>    body    授权对象ID。
  --del_roles.[N].inherit
    optional    boolean    body    是否继承授权。
  --del_roles.[N].role_id
    optional    string    body    角色 ID。
  --del_roles.[N].target_ids.[N]
    optional    array<string>    body    授权对象ID。
  --type
    optional    string    body    授权类型，授权eps时传resource。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add_roles": [
      {
        "inherit": true,
        "role_id": "value",
        "target_ids": [
          {}
        ]
      }
    ],
    "del_roles": [
      {
        "inherit": true,
        "role_id": "value",
        "target_ids": [
          {}
        ]
      }
    ],
    "type": "value",
    "update_all_trust_domain": true
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
