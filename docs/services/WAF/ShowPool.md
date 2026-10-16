# ShowPool

查询实例组详情

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/pool/{{pool_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pool_id
    required    string    path    **参数解释：**
    实例组ID（通过调用WAF的ListPools接口获取所有实例组信息查询实例组ID）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
```

## 请求示例

```bash
hcloud WAF ShowPool --cli-profile=profileName --project_id=value --pool_id=value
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
  "description": "description_3d330a56018a",
  "enterprise_project_id": "0",
  "hosts": [
    {
      "id": "id_98790a4990a1",
      "name": "www.test.com"
    }
  ],
  "id": "id_01fc8212735e",
  "instances": [
    {
      "id": "id_ee72b93b0f94",
      "name": "name_78b221e9a884",
      "service_ip": "1.1.1.1"
    }
  ],
  "name": "name_591ba3909d95",
  "region": "region_fda9ff0a2bbf",
  "type": "type_e26377ec3eef",
  "vpc_id": "vpc_id_175c24dd75fb"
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
