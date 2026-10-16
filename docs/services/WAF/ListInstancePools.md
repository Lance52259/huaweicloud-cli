# ListInstancePools

查询实例组列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --detail
    optional    boolean    query    **参数解释：**
    是否查询实例组详细信息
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
  --name
    optional    string    query    **参数解释：**
    模糊查询，实例组名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0,100]
    **默认取值：**
    10
  --type
    optional    array<string>    query    **参数解释：**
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
    optional    string    query    **参数解释：**
    实例组关联的vpc_id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListInstancePools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListInstancePools --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": true,
    "enterprise_project_id": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1,
    "type": [
      "value1"
    ],
    "vpc_id": "value"
  }
}
```

```bash
hcloud WAF ListInstancePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    符合条件的实例组总数。
    **取值范围：**
    不涉及
  items.[N].id
    string    **参数解释：**
    实例组ID，用于唯一标识一个实例组。
    **取值范围：**
    不涉及
  items.[N].name
    string    **参数解释：**
    实例组名称。
    **取值范围：**
    不涉及
  items.[N].region
    string    **参数解释：**
    实例组所在的区域（Region）。
    **取值范围：**
    不涉及
  items.[N].type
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
  items.[N].vpc_id
    string    **参数解释：**
    实例组关联的虚拟私有云ID。
    **取值范围：**
    不涉及
  items.[N].description
    string    **参数解释：**
    实例组的描述信息。
    **取值范围：**
    不涉及
  items.[N].hosts.[N].id
    string    资源id
  items.[N].hosts.[N].name
    string    资源名称
  items.[N].hosts.[N].service_ip
    string    引擎实例IP
  items.[N].instances.[N].id
    string    资源id
  items.[N].instances.[N].name
    string    资源名称
  items.[N].instances.[N].service_ip
    string    引擎实例IP
  items.[N].enterprise_project_id
    string    **参数解释：**
    实例组关联的企业项目ID。
    **取值范围：**
    - 0：代表default企业项目
    - 其他为企业项目ID，长度为36个字符
  items.[N].create_time
    integer    **参数解释：**
    实例组创建时间。Unix时间戳格式，单位为毫秒（ms）。
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": 0,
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
  ],
  "total": 1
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
