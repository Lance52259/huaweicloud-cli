# ShowRolePolicyDetail

查询策略详情。

curl命令调用示例:
```
curl -i -k -H 'Accept:application/json' -H 'Content-Type:application/json;charset=utf8' -H "x-auth-token:$token" -X GET https:/{endpoint}/v3.0/rest/vdc/OS-ROLE/roles/{id}
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/OS-ROLE/roles/{{role_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --role_id
    required    string    path    角色ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowRolePolicyDetail --cli-profile=profileName --role_id=value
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
    "catalog": null,
    "cloud_platform": null,
    "description": "",
    "description_cn": null,
    "display_name": "aa",
    "domain_id": "ad1899fdf8b44a56a6ca3ed671f61b0a",
    "domain_name": "Zglvdc",
    "flag": null,
    "id": "9aba112969514115895ef535c515811a",
    "name": null,
    "policy": {
      "Depends": [],
      "Statement": [
        {
          "Action": [
            "moscapp:operation:console",
            "moscapp:operation-metering-report:console",
            "moscapp:operation-metering-report:action",
            "moscapp:operation-metering-tenant-report:get"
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
