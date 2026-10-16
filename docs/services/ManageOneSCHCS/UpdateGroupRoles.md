# UpdateGroupRoles

更新用户组权限。

curl命令调用示例:

```

curl -v -H "Content-Type:application/json" -X PUT -d "{json}"
"https://ip:port/rest/vdc/v3.2/groups/2ab7110a69b24b91861264b62ab36e23/roles"

```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.2/groups/{{group_id}}/roles`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组id。
  --group.action
    required    string    body    操作。add或者delete。
  --group.roles.[N].id
    required    string    body    权限ID。
  --group.roles.[N].inherit
    required    boolean    body    权限是否继承，ECS 策略不支持继承授权。
  --group.account_id
    optional    string    body    云联邦HCS账户。授权云联邦HCS角色时，必须指定 account_id。
  --group.roles.[N].targets.[N].id
    optional    string    body    资源空间ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateGroupRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group": {
      "account_id": "value",
      "action": "value",
      "roles": [
        {
          "id": "value",
          "inherit": true,
          "targets": [
            {
              "id": "value"
            }
          ]
        }
      ]
    }
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
