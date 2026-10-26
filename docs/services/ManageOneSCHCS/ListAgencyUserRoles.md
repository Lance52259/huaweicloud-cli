# ListAgencyUserRoles

查询代维管理员代维关系授权的角色。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://{endpoint}/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23/roles"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|120次/分钟|
|吞吐量|20次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vdc/v3.0/agencies/users/{{user_id}}/roles`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    path    用户id，长度：1到36个字符。
  --limit
    optional    integer    query    限制每页显示的条目数量，取值范围为1到1000，默认为20。
  --start
    optional    integer    query    分页查询的起始位置，取值范围为0到2147483647，默认从0开始。
  --target_ids.[N]
    optional    array<string>    query    对象id列表，列表最大长度：100。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ListAgencyUserRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAgencyUserRoles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "limit": 1,
    "start": 1,
    "target_ids.[N]": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ListAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "roles": [
    {
      "assign_type": "AgencyDomain",
      "description": "全部云服务管理员（除IAM管理权限）",
      "description_cn": "Tenant Administrator (Exclude IAM)",
      "display_name": "Tenant Administrator",
      "domain_id": "4bfcab64f66e404cac043311944e75cd",
      "domain_name": "domainName",
      "id": "fa163e258f6fdf4a0ac2d5b45e3168d1",
      "inherit": true,
      "name": "te_admin",
      "target_id": "4bfcab64f66e404cac043311944e75cd",
      "target_name": "domainName"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
