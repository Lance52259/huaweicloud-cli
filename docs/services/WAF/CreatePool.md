# CreatePool

创建实例组

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/premium-waf/pool`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --name
    required    string    body    **参数解释：**
    实例组名称，用于标识实例组，便于管理和识别。
    **约束限制：**
    不涉及
    **取值范围：**
    只能由英文字母、数字、下划线、中划线和点组成，且长度为1~256个字符
    **默认取值：**
    不涉及
  --region
    required    string    body    **参数解释：**
    实例组所在的区域（Region）。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --type
    required    string    body    **参数解释：**
    实例组类型
    **约束限制：**
    不涉及
    **取值范围：**
    - elb: 基础elb类型
    - elb-v2: elb-v2类型
    - elb-shadow: saas化elb类型
    - standard-container: 反向代理独享引擎组（云内，承载租户专用）
    - standard-cloud: 反向代理独享引擎组（云内）
    - standard: 反向代理独享引擎组（云外）
    - detector-cloud: 旁路检测独享引擎组（云内）
    - detector: 旁路检测独享引擎组（云外）
    **默认取值：**
    不涉及
  --vpc_id
    required    string    body    **参数解释：**
    实例组关联的VPC ID（通过调用虚拟私有云ListVpcs接口获取所有的VPC列表查询VPC的ID）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --description
    optional    string    body    **参数解释：**
    实例组描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF CreatePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreatePool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "region": "value",
    "type": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF CreatePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    实例组ID，用于唯一标识一个实例组。
    **取值范围：**
    不涉及
  name
    string    **参数解释：**
    实例组名称。
    **取值范围：**
    不涉及
  region
    string    **参数解释：**
    实例组所在的区域（Region）。
    **取值范围：**
    不涉及
  type
    string    **参数解释：**
    实例组类型。
    **取值范围：**
    - elb：基础elb类型
    - elb-v2：elb-v2类型
    - elb-shadow：saas化elb类型
    - standard-container：反向代理独享引擎组（云内，承载租户专用）
    - standard-cloud：反向代理独享引擎组（云内）
    - standard：反向代理独享引擎组（云外）
    - detector-cloud：旁路检测独享引擎组（云内）
    - detector：旁路检测独享引擎组（云外）
  vpc_id
    string    **参数解释：**
    实例组关联的虚拟私有云ID。
    **取值范围：**
    不涉及
  description
    string    **参数解释：**
    实例组的描述信息。
    **取值范围：**
    不涉及
  hosts.[N].id
    string    资源id
  hosts.[N].name
    string    资源名称
  hosts.[N].service_ip
    string    引擎实例IP
  instances.[N].id
    string    资源id
  instances.[N].name
    string    资源名称
  instances.[N].service_ip
    string    引擎实例IP
  enterprise_project_id
    string    **参数解释：**
    实例组关联的企业项目ID。
    **取值范围：**
    - 0：代表default企业项目
    - 其他为企业项目ID，长度为36个字符
  create_time
    integer    **参数解释：**
    实例组创建时间。Unix时间戳格式，单位为毫秒（ms）。
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1649217360674,
  "description": "测试实例组",
  "enterprise_project_id": "0",
  "hosts": [],
  "id": "id_01fc8212735e",
  "instances": [],
  "name": "test",
  "region": "cn-north-4",
  "type": "elb",
  "vpc_id": "d7b6a5ff-6c53-4cd4-9d57-f20ee8753056"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
