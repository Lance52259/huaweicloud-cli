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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
