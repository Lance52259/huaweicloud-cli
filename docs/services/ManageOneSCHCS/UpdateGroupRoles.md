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

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateGroupRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
