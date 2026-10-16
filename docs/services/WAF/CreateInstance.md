# CreateInstance

创建WAF独享引擎实例。独享模式支持的局点包括：华东-青岛、中东-利雅得、华北-北京一、华北-北京四、华北-乌兰察布一、华东-上海一、华东-上海二、华南-广州、华南-深圳、中国-香港、西南-贵阳一、亚太-曼谷、 亚太-新加坡、非洲约翰内斯堡、土耳其-伊斯坦布尔；普通租户类独享支持的局点：华北-北京四、华东-上海一、华南-广州、中国-香港、亚太-曼谷、 亚太-新加坡。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/premium-waf/instance`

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
  --arch
    required    string    body    独享引擎CPU架构，例如：x86与arm
  --available_zone
    required    string    body    需要创建独享引擎的可用区，例如：北京四可用区1（cn-north-4a）
  --count
    required    integer    body    申请的独享引擎数量
  --instancename
    required    string    body    独享引擎名称前缀
  --region
    required    string    body    需要创建独享引擎的局点，例如：北京四（cn-north-4）
  --security_group.[N]
    required    array<string>    body    独享引擎需要绑定的安全组ID（通过调用虚拟私有云ListSecurityGroups接口获取所有的安全组列表查询安全组的ID，如果需要关联企业项目，则调用虚拟私有云的接口也需要关联企业项目ID）
  --specification
    required    string    body    独享引擎版本规格 
     - waf.instance.enterprise：企业版，对应控制台WI-500规格 
     - waf.instance.professional：专业版，对应控制台WI-100规格
  --subnet_id
    required    string    body    独享引擎所在VPC内的子网ID（通过调用虚拟私有云ListSubnets接口获取所有的子网列表查询子网的ID，如果需要关联企业项目，则调用虚拟私有云的接口也需要关联企业项目ID）
  --vpc_id
    required    string    body    独享引擎所在VPC的ID（通过调用虚拟私有云ListVpcs接口获取所有的VPC列表查询VPC的ID，如果需要关联企业项目，则调用虚拟私有云的接口也需要关联企业项目ID）
  --anti_affinity
    optional    boolean    body    是否开启反亲和。仅资源租户独享实例支持该特性。
  --chargemode
    optional    integer    body    收费模式，当前仅支持按需收费（30）
  --cpu_flavor
    optional    string    body    独享引擎ECS规格，实例规格。创建资源租户类独享引擎可不填该参数，创建普通租户独享引擎必填该参数。普通租户类独享引擎具体支持的规格以waf控制台上支持的规格为准，如8U32G的ECS规格
  --res_tenant
    optional    boolean    body    是否为资源租户类，默认值为false。 
     - true: 资源租户类 
     - false: 普通租户类
  --tags.[N].key
    optional    string    body    标签键
  --tags.[N].value
    optional    string    body    标签值
```

## 请求示例

1. 执行 `hcloud WAF CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "anti_affinity": true,
    "arch": "value",
    "available_zone": "value",
    "chargemode": 1,
    "count": 1,
    "cpu_flavor": "value",
    "instancename": "value",
    "region": "value",
    "res_tenant": true,
    "security_group": [
      {}
    ],
    "specification": "value",
    "subnet_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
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
hcloud WAF CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    引擎实例ID
  instances.[N].name
    string    引擎实例名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "id": "50a6b6c9bdb643f9a8038976fc58ad02",
      "name": "demo-6wvl"
    }
  ]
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
