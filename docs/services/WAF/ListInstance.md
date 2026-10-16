# ListInstance

查询WAF独享引擎列表。独享模式只在部分局点支持，包括：华北-北京四、华东-上海一、华南-广州、华南-深圳  、中国-香港、亚太-曼谷、 亚太-新加坡。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/instance`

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
  --instancename
    optional    string    query    **参数解释：**
    模糊查询，独享引擎名称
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
    [0, 总数据量]
    **默认取值：**
    10
```

## 请求示例

1. 执行 `hcloud WAF ListInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instancename": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud WAF ListInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    独享引擎实例数量
  purchased
    boolean    是否曾经购买过独享引擎
  items.[N].id
    string    独享引擎实例ID
  items.[N].instancename
    string    独享引擎实例名称
  items.[N].region
    string    独享引擎实例Region ID
  items.[N].zone
    string    可用区ID
  items.[N].arch
    string    CPU架构
  items.[N].cpu_flavor
    string    ECS规格
  items.[N].vpc_id
    string    独享引擎实例所在VPC ID
  items.[N].subnet_id
    string    独享引擎实例所在VPC的子网ID
  items.[N].service_ip
    string    独享引擎实例的业务面IP
  items.[N].security_group_ids.[N]
    array<string>    独享引擎绑定的安全组
  items.[N].status
    integer    **参数解释：**
    独享引擎计费状态标识，用于指示独享引擎当前的计费使用状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：正常计费
     - 1：冻结，资源和数据会保留，但租户无法再正常使用云服务
     - 2：终止，资源和数据将清除
    **默认取值：**
    不涉及
  items.[N].run_status
    integer    **参数解释：**
    独享引擎运行状态标识，用于反映独享引擎当前的运行生命周期状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：创建中
     - 1：运行中
     - 2：删除中
     - 3：已删除
     - 4：创建失败
     - 5：已冻结
     - 6：异常
     - 7：更新中
     - 8：更新失败
    **默认取值：**
    不涉及
  items.[N].access_status
    integer    **参数解释：**
    独享引擎接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    
    **默认取值：**
    不涉及
  items.[N].upgradable
    integer    独享引擎是否可升级（0：不可升级，1：可升级）
  items.[N].cloudServiceType
    string    云服务代码。 仅作为标记，用户可忽略。
  items.[N].resourceType
    string    云服务资源类型，仅作为标记，用户可忽略。
  items.[N].resourceSpecCode
    string    云服务资源代码。仅作为标记，用户可忽略。
  items.[N].specification
    string    独享引擎ECS规格，如"8vCPUs | 16GB"
  items.[N].hosts.[N].id
    string    防护域名ID
  items.[N].hosts.[N].hostname
    string    防护域名
  items.[N].serverId
    string    独享引擎ECS ID
  items.[N].create_time
    integer    引擎实例创建时间
  items.[N].instance_name
    string    独享引擎实例名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "access_status": 1,
      "arch": "x86",
      "cloudServiceType": "hws.service.type.waf",
      "cpu_flavor": "Si2.2xlarge.2",
      "create_time": 1649217360674,
      "hosts": [
        {
          "hostname": "demo.www.com",
          "id": "c3be17bbe3a641c7a1ded6019c377402"
        }
      ],
      "id": "0619871acb764d48a112695e8f7cbb10",
      "instance_name": "0412elb",
      "region": "region-01-7",
      "resourceSpecCode": "waf.instance.enterprise",
      "resourceType": "hws.resource.type.waf.instance",
      "run_status": 2,
      "security_group_ids": [
        "34287bdb-7aba-471a-b041-27427f1af76a"
      ],
      "serverId": "477353dc-8687-4bf4-b45b-1d7fee74fa63",
      "service_ip": "192.168.10.68",
      "specification": "8vCPUs | 16GB",
      "status": 0,
      "subnet_id": "74d1b5a6-c7eb-4e9a-8372-181212552fcc",
      "upgradable": 0,
      "vpc_id": "13718074-a3f9-408d-82aa-3c41ef55e589",
      "zone": "region-01-7a"
    }
  ],
  "purchased": true,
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
