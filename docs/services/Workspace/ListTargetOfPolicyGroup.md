# ListTargetOfPolicyGroup

查询指定策略组所应用的对象。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/policy-groups/{{policy_group_id}}/targets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_group_id
    required    string    path    策略组id。
  --limit
    optional    integer    query    每页数量。范围0-1000。
  --offset
    optional    string    query    偏移量。
  --target_name
    optional    string    query    对象名称，支持模糊查询。
  --target_type
    optional    string    query    应用对象的类型。
    - INSTANCE：表示桌面。
    - USER：表示用户。
    - OU：表示组织单元。
    - CLIENTIP：终端IP地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListTargetOfPolicyGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListTargetOfPolicyGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "policy_group_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value",
    "target_name": "value",
    "target_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListTargetOfPolicyGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  targets.[N].target_id
    string    对象ID。
  targets.[N].target_name
    string    对象名称，长度不能超过64个字符。
  targets.[N].target_type
    string    对象类型。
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
  targets.[N].target_domain
    string    对象所在域。
  total_count
    integer    用户列表数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "targets": [
    {
      "target_id": "S-1-5-21-1065092785-1316984780-3147557180-9999",
      "target_name": "All-Targets-123",
      "target_type": "USER"
    },
    {
      "target_id": "192.168.1.1",
      "target_name": "192.168.1.1",
      "target_type": "CLIENTIP"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
