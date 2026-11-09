# CreateAccessPolicy

该接口用于创建接入策略。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/access-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy.access_control_type
    optional    string    body    访问控制类型。默认为接入类型
    * ACCESS_TYPE： 接入类型
    * IP_WHITE_LIST： IP白名单
  --policy.blacklist_type
    optional    string    body    黑名单类型，当前黑名单只支持互联网。
    * INTERNET： 互联网
  --policy.ip_list.[N].ip_address
    optional    string    body    ip地址。
  --policy.ip_list.[N].subnet_mask
    optional    string    body    子网掩码。
  --policy.ip_total_count
    optional    integer    body    策略总数。
  --policy.is_block_all
    optional    boolean    body    IP白名单是否禁止所有Ip接入。is_enable为false时，无法修改此值。此值也只能单独更新。
  --policy.is_enable
    optional    boolean    body    IP白名单是否生效。只能单独更新，此值的优先级最高，传此值只修改该策略是否生效。
  --policy.policy_name
    optional    string    body    策略名。
  --policy_objects_list.[N].object_id
    optional    string    body    黑名单中的对象id。
  --policy_objects_list.[N].object_name
    optional    string    body    对象名。后续此参数不会校验。
  --policy_objects_list.[N].object_type
    optional    string    body    对象类型。
    * USER： 用户
    * USERGROUP： 用户组
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateAccessPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy": {
      "access_control_type": "ACCESS_TYPE",
      "blacklist_type": "INTERNET",
      "ip_list": [
        {
          "ip_address": "string",
          "subnet_mask": "string"
        }
      ],
      "ip_total_count": 0,
      "is_block_all": true,
      "is_enable": true,
      "policy_name": "string"
    },
    "policy_objects_list": [
      {
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
