# CreateV2Workspace

创建工作空间。创建工作空间接口存在同名校验，不支持创建重复名称的工作空间，并且同一账户下最多可创建5个工作空间。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --metastore_id
    required    string    body    **参数解释**：LakeFormation服务的实例ID，可在LakeFormation控制台实例列表中查看，或通过调用LakeFormation服务的查询实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：工作空间名称。
    **约束限制**：不涉及。
    **取值范围**：长度为4~32的英文字母、数字、下划线和中划线的组合。
    **默认取值**：不涉及。
  --cross_tenant_access
    optional    boolean    body    **参数解释**：是否跨租户访问。
    **取值范围**：
      - true：允许跨租户访问。
      - false：不允许跨租户访问。
  --description
    optional    string    body    **参数解释**：用户输入的描述。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~255个字符。
    **默认取值**：不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：企业项目ID，获取方法，请参见[获取企业项目ID](aidatalake_02_0042.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为0~128个英文字母、数字、下划线和中划线的组合。
    **默认取值**：0。
  --tags.[N].key
    optional    string    body    **参数解释**：资源标签的键。
    **约束限制**：不涉及。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --target_domain_id
    optional    string    body    **参数解释**：目标租户Domain ID。
    **取值范围**：长度为1~64的英文字母、数字和中划线的组合。
  --target_project_id
    optional    string    body    **参数解释**：目标租户Project ID。
    **取值范围**：长度为1~64的英文字母、数字和中划线的组合。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Workspace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Workspace --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cross_tenant_access": true,
    "description": "aidatalake",
    "enterprise_project_id": "0",
    "metastore_id": "2180518f-42b8-4947-b20b-adfc53981a25",
    "name": "aidatalake",
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "target_domain_id": "string",
    "target_project_id": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Workspace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：工作空间ID。
    **取值范围**：长度为1~36的英文字母、数字和中划线的组合。
  name
    string    **参数解释**：工作空间名称。
    **约束限制**：不涉及。
    **取值范围**：长度为4~32的英文字母、数字、下划线和中划线的组合。
    **默认取值**：不涉及。
  description
    string    **参数解释**：用户输入的描述。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~255个字符。
    **默认取值**：不涉及。
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  create_domain_name
    string    **参数解释**：创建账号名称。
    **取值范围**：长度为0~64个英文字母、数字、下划线和中划线的组合。
  create_user_name
    string    **参数解释**：创建用户名称。
    **取值范围**：长度为0~64个英文字母、数字、下划线和中划线的组合。
  metastore_id
    string    **参数解释**：LakeFormation服务的实例ID，可在LakeFormation控制台实例列表中查看，或通过调用LakeFormation服务的查询实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  enterprise_project_id
    string    **参数解释**：企业项目ID。
    **取值范围**：长度为0~128的英文字母、数字、中划线和下划线的组合。
  enterprise_project_id
    string    **参数解释**：企业项目ID，获取方法，请参见[获取企业项目ID](aidatalake_02_0042.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为0~128个英文字母、数字、下划线和中划线的组合。
    **默认取值**：0。
  tags.[N].key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  tags.[N].value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  cross_tenant_access
    boolean    **参数解释**：是否跨租户访问。
    **取值范围**：
      - true：允许跨租户访问。
      - false：不允许跨租户访问。
  target_domain_id
    string    **参数解释**：目标租户Domain ID。
    **取值范围**：长度为1~64的英文字母、数字和中划线的组合。
  target_project_id
    string    **参数解释**：目标租户Project ID。
    **取值范围**：长度为1~64的英文字母、数字和中划线的组合。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_domain_name": "admin",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "create_user_name": "user",
  "cross_tenant_access": true,
  "description": "aidatalake",
  "enterprise_project_id": {},
  "id": "e935d0ef-f4eb-4b95-aff1-9d33ae9f57a6",
  "metastore_id": "2180518f-42b8-4947-b20b-adfc53981a25",
  "name": "aidatalake",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "target_domain_id": "string",
  "target_project_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
