# CreateInferIntranetConnection

本接口用于在指定Region中创建内网接入点，适用于需要为应用程序或服务配置内网连接的场景。调用此接口前，确保已具备相应的创建权限，并提供必要的参数，如Region ID、内网接入点名称和网络配置信息。创建成功后，系统将生成一个内网接入点，并返回该接入点的详细信息，包括接入点ID、创建时间、状态等。如果提供的参数无效或内网接入配置冲突，将返回相应的异常信息，提示用户检查输入数据的有效性和配置冲突情况。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/intranet-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scene
    required    string    body    **参数解释：**
    内网访问场景。
    **约束限制：**
    不涉及。
    **取值范围：**
    - VPC：用户VPC网络接入场景
    - POOL：用户资源池网络接入场景
    **默认取值：**
    不涉及。
  --custom_urls.[N]
    optional    array<string>    body    **参数解释：**
    自定义URL，格式为：{协议}://{域名}{路径}
    **约束限制：**
    url个数不超过10个，单个url长度不超过1024。
    **取值范围：**
    - 协议范围：http，https，wss，ws。
    - 域名范围：支持域名或IP:端口。域名长度不超过63，包含字母、数字、中划线（-)且不能以中划线（-)开头或结尾，顶级域名不能包含数字；端口范围为1-65535。
    - 路径范围：斜杠（/）开头，仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径。
    **默认取值：**
    不涉及。
  --dispatcher_group_id
    optional    string    body    **参数解释：**
    服务绑定的dispatcher组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --pool_id
    optional    string    body    **参数解释：**
    资源池id POOL场景需要填写。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --service_id
    optional    string    body    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    type为SERVICE时，必填。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --subnet_id
    optional    string    body    **参数解释：**
    子网 ID，VPC场景需要填写。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --type
    optional    string    body    **参数解释：**
    内网访问接入粒度，不填默认为SERVICE
    **约束限制：**
    不涉及。
    **取值范围：**
    - SERVICE：服务粒度。
    - GLOBAL：global粒度。
    **默认取值：**
    默认为SERVICE。
  --vpc_id
    optional    string    body    **参数解释：**
    VPC ID，VPC场景需要填写。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateInferIntranetConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateInferIntranetConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_urls": [
      {}
    ],
    "dispatcher_group_id": "ca29ce14-b475-4bee-93b4-24951e280c77",
    "pool_id": "",
    "scene": "VPC",
    "service_id": "7c16a4f2-b85e-4df1-8538-70dcc373c39a",
    "subnet_id": "f4f58570-0f91-43c6-9981-8f19397caab4",
    "type": "SERVICE",
    "vpc_id": "ea697f73-ffc8-40bc-a11f-e8a6bfc8ae36"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateInferIntranetConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "applicant_user_name": "user_name****example",
  "dispatcher_group_id": "ca29ce14-b475-4bee-93b4****example",
  "id": "566149dd-d0ce-43e6-9f2d-57608a36de80",
  "owner_domain_name": "domain_name****example",
  "scene": "VPC",
  "service_id": "e78773fa-4b27-446e-801d-4****example",
  "service_name": "service-ll-722-10",
  "status": "CONNECTING",
  "subnet_id": "339e64b8-ec66-4a08-b710-c****example",
  "type": "SERVICE",
  "vpc_id": "15e04c58-45df-44ee-8b5c-****example"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
