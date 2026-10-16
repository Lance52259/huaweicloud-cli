# BatchUpdateTargetOfPolicyGroup

批量增加、删除应用对象到指定策略组。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/policy-groups/{{policy_group_id}}/targets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
  --add.[N].target_domain
    optional    string    body    对象所在域。
  --add.[N].target_id
    optional    string    body    对象ID。
  --add.[N].target_name
    optional    string    body    对象名称，长度不能超过64个字符。
  --add.[N].target_type
    optional    string    body    对象类型。
    - INSTANCE：表示桌面。
      target_id：为桌面的SID。
      target_name：为桌面name。
    - USER：表示用户。
      target_id：为用户ID。
      target_name：为用户name。
    - USERGROUP：表示用户组。
      target_id：为用户组ID。
      target_name：为用户组name。
    - CLIENTIP：终端IP地址。
      target_id：终端IP地址。
      target_name：终端IP地址。
    - OU：组织单元。
      target_id：OUID。
      target_name：OU名称。
    - DESKTOPSPOOL：表示桌面池。
      target_id：为桌面池的ID。
      target_name：为桌面池name。
    - ALL：表示所有桌面。
      target_id：default-apply-all-targets。
      target_name：All-Targets。
    - DESKTOP_TAG：表示桌面标签。
      target_id：标签的key|标签的value。
      target_name：标签的key|标签的value。
  --delete.[N].target_domain
    optional    string    body    对象所在域。
  --delete.[N].target_id
    optional    string    body    对象ID。
  --delete.[N].target_name
    optional    string    body    对象名称，长度不能超过64个字符。
  --delete.[N].target_type
    optional    string    body    对象类型。
    - INSTANCE：表示桌面。
      target_id：为桌面的SID。
      target_name：为桌面name。
    - USER：表示用户。
      target_id：为用户ID。
      target_name：为用户name。
    - USERGROUP：表示用户组。
      target_id：为用户组ID。
      target_name：为用户组name。
    - CLIENTIP：终端IP地址。
      target_id：终端IP地址。
      target_name：终端IP地址。
    - OU：组织单元。
      target_id：OUID。
      target_name：OU名称。
    - DESKTOPSPOOL：表示桌面池。
      target_id：为桌面池的ID。
      target_name：为桌面池name。
    - ALL：表示所有桌面。
      target_id：default-apply-all-targets。
      target_name：All-Targets。
    - DESKTOP_TAG：表示桌面标签。
      target_id：标签的key|标签的value。
      target_name：标签的key|标签的value。
```

## 请求示例

1. 执行 `hcloud Workspace BatchUpdateTargetOfPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchUpdateTargetOfPolicyGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "add": [
      {
        "target_domain": "value",
        "target_id": "value",
        "target_name": "value",
        "target_type": "value"
      }
    ],
    "delete": [
      {
        "target_domain": "value",
        "target_id": "value",
        "target_name": "value",
        "target_type": "value"
      }
    ]
  },
  "path": {
    "policy_group_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchUpdateTargetOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
