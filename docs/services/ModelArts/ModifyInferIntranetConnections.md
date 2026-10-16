# ModifyInferIntranetConnections

本接口用于修改添加内网自定义URL请求，适用于需要同时更新或者添加多个内网接入点的场景。调用此接口前，确保调用者具备相应的更新权限，提供需要更新的参数，如IP地址、VPC ID、子网ID等。指定的内网接入点将添加新的配置，新的配置将对相关服务生效。如果提供的内网接入点ID列表中包含无效或不存在的ID，接口将返回相应的异常信息，提示用户检查ID的有效性，如果提供的更新参数不符合格式要求（如IP地址格式不正确），接口将返回相应的异常信息，提示用户检查参数的有效性。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/intranet-connection/{{id}}/modify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    参数解释：
    内网接入id。id可以根据[查询当前租户的内网接入申请列表](ListInferIntranetConnectionApplications.xml)返回body的id字段得到。
    约束限制：
    不涉及。
    取值范围：
    不涉及。
    默认取值：
    不涉及。
  --custom_urls.[N]
    required    array<string>    body    **参数解释：**
    自定义URL，格式为：{协议}://{域名}{路径}
    **约束限制：**
    url个数不超过10个，单个url长度不超过1024。
    **取值范围：**
    - 协议范围：http，https，wss，ws。
    - 域名范围：支持域名或IP:端口。域名长度不超过63，包含字母、数字、中划线（-)且不能以中划线（-)开头或结尾，顶级域名不能包含数字；端口范围为1-65535。
    - 路径范围：斜杠（/）开头，仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts ModifyInferIntranetConnections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ModifyInferIntranetConnections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_urls": [
      {}
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts ModifyInferIntranetConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  applicant_user_name
    string    **参数解释：**
    申请方用户名。
    **取值范围：**
    不涉及。
  id
    string    **参数解释：**
    内网接入id。
    **取值范围：**
    不涉及。
  message
    string    **参数解释：**
    申请描述。
    **取值范围：**
    不涉及。
  owner_domain_name
    string    **参数解释：**
    审核方domain name。
     **取值范围：**
    不涉及。
  scene
    string    **参数解释：**
    内网访问场景。
    **约束限制：**
    不涉及。
    **取值范围：**
    - POOL：用户资源池接入场景
    - VPC：用户VPC接入场景
    **默认取值：**
    不涉及。
  service_id
    string    **参数解释：**
    服务ID。
    **取值范围：**
    不涉及。
  service_name
    string    **参数解释：**
    服务名。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    内网接入状态，支持列表查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    - APPROVING：审批中
    - REJECTED：拒绝
    - CONNECTING：接入中
    - CONNECTED：已接入
    - CANCELED：已取消
    - FAILED：失败
    - DELETING：删除中
    **默认取值：**
    不涉及。
  subnet_id
    string    **参数解释：**
    子网ID。
    **取值范围：**
    不涉及。
  url_list.[N]
    array<string>    **参数解释：**
    访问地址列表。
  custom_url_list.[N]
    array<string>    **参数解释：**
    访问地址列表。
  vpc_id
    string    **参数解释：**
    VPC ID。
    **取值范围：**
    不涉及。
  dispatcher_group_id
    string    **参数解释：**
    服务绑定的dispatcher组ID。
    **取值范围：**
    不涉及。
  type
    string    **参数解释：**
    接入粒度：SERVICE、GLOBAL
    **取值范围：**
    不涉及。
  maos_network_name
    string    **参数解释：**
    资源池网络名称。
    **取值范围：**
    不涉及。
  service_type
    string    **参数解释：**
    服务类型。
    **取值范围：**
    不涉及。
  pool_id
    string    **参数解释：**
    资源池ID。
    **取值范围：**
    不涉及。
  create_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  update_at
    string    **参数解释：**
    修改时间。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applicant_user_name": "user_name***example",
  "custom_url_list": [
    "http://100.**.**.**/v2/infer/ef4080a5-61c1-446c-a909-1088c18bc9df"
  ],
  "dispatcher_group_id": "ca29ce14-b475-4bee-93b4-24951e280c77",
  "id": "8cc00668-4b94-49bb-a79d-2581e9028b32",
  "message": "Failed to delete lan client: 184b8383-512d-4fbf-88a7-f9c2aec1d0fd, {\"error_code\":\"EndPoint.0005\",\"error_msg\":\"The requested resource does not exist.\",\"request_id\":\"169eb55e-945b-48d4-8f33-dfbd41e434b2\"}",
  "owner_domain_name": "domain_name***example",
  "scene": "VPC",
  "service_id": "ef4080a5-61c1-446c-a909-1088c18bc9df",
  "service_name": "service_name***example",
  "status": "CONNECTED",
  "subnet_id": "f4f58570-0f91-43c6-9981-8f19397caab4",
  "type": "SERVICE",
  "url_list": [
    "http://100.**.**.**/v2/infer/ef4080a5-61c1-446c-a909-1088c18bc9df"
  ],
  "vpc_id": "ea697f73-ffc8-40bc-a11f-e8a6bfc8ae36"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
