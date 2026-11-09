# CreateAuthorization

配置授权接口用于配置ModelArts的授权。该接口适用于以下场景：当需要为IAM子用户设置访问ModelArts的权限时，管理员可通过此接口配置授权。使用该接口的前提条件是管理员具备IAM系统的Security Administrator权限，并且需要为子用户设置访问密钥。配置完成后，子用户将被授予访问ModelArts资源的权限，从而能够正常使用训练管理、开发环境、数据管理、在线服务等功能。若管理员无权限操作或子用户不存在，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/authorizations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --content
    required    string    body    **参数解释**：授权内容。
    **约束限制**：
    - 当授权类型是委托，该字段为委托名称。
    - 当授权类型是访问密钥，该字段为访问密钥ID（AK）。
    
    **取值范围**：长度限制64个字符。
    **默认取值**：不涉及。
  --secret_key
    optional    string    body    **参数解释**：秘密访问密钥（SK）。
    **约束限制**：仅当授权类型为访问密钥时，需要该字段。
    **取值范围**：字符串长度为40，支持大小写字母、数字。
    **默认取值**：不涉及。
  --type
    optional    string    body    **参数解释**：授权类型。推荐使用委托方式。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - agency：委托
    - credential：访问密钥（AK/SK）
    
    **默认取值**：不涉及。
  --user_id
    optional    string    body    **参数解释**：用户ID，获取方法请参见[获取用户ID和名称](modelarts_03_0006.xml)。当user_id为all时，表示对所有IAM子用户进行授权，如果已有部分用户已授权，则更新授权。仅当授权类型为委托时，需要该字段。
    **约束限制**：不涉及。
    **取值范围**：字符串长度在3到32个字符之间，支持大小写字母、数字、中划线。
    **默认取值**：不涉及。
  --user_name
    optional    string    body    **参数解释**：用户名。
    **约束限制**：当user_id为all-users时，显示为所有用户。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --user_type
    optional    string    body    **参数解释**：用户类型。
    **约束限制**：不涉及。
    **取值范围**：枚举类型，取值如下：
    - iam：授权对象类型是IAM子用户，必传字段user_id。
    - federate：授权对象类型是联邦用户，必传字段user_name，user_id不传。
    - federation-group：授权对象类型是联邦用户组，必传字段user_id，值为联邦用户组的id。
    - grant：授权对象类型是委托用户，必传字段user_id，值为委托用户的委托id。
    - all-users：授权对象类型是所有用户，必传字段user_id值是all。
    
    **默认取值**：IAM。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateAuthorization --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "content": "modelarts_agency",
    "secret_key": "****ypbrPP2EKBdmzfi2EaR0DOVCFvPizLjL****",
    "type": "agency",
    "user_id": "****d80fb058844ae8b82aa66d9fe****",
    "user_name": "string",
    "user_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "true"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
