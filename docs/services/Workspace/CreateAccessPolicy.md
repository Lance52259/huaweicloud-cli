# CreateAccessPolicy

该接口用于创建接入策略。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/access-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Workspace CreateAccessPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateAccessPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy": {
      "access_control_type": "value",
      "blacklist_type": "value",
      "ip_list": [
        {
          "ip_address": "value",
          "subnet_mask": "value"
        }
      ],
      "ip_total_count": 1,
      "is_block_all": true,
      "is_enable": true,
      "policy_name": "value"
    },
    "policy_objects_list": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
