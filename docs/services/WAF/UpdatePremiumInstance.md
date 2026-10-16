# UpdatePremiumInstance

操作WAF独享引擎

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/premium-waf/instance/{{instance_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    独享引擎ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --action
    required    string    body    **参数解释：**
    独享引擎操作名称，目前支持 upgrade（升级） ，rollback（升级后回滚），security_groups（切换安全组）
    **约束限制：**
    不涉及
    **取值范围：**
    - upgrade
    - rollback
    - security_groups
    **默认取值：**
    不涉及
  --params.[N]
    optional    array<string>    body    **参数解释：**
     具体的请求参数，操作为upgrade（升级） 、rollback（升级后回滚）时无需填写，操作为 security_groups（切换安全组）时，参数为安全组的id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF UpdatePremiumInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdatePremiumInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "params": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud WAF UpdatePremiumInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    独享引擎ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  instancename
    string    **参数解释：**
    独享引擎名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  serverId
    string    **参数解释：**
    独享引擎ECS ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  region
    string    **参数解释：**
    Region代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  zone
    string    **参数解释：**
    可用区代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  arch
    string    **参数解释：**
    CPU架构代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  cpu_flavor
    string    **参数解释：**
    ECS规格代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  vpc_id
    string    **参数解释：**
    独享引擎所在VPC ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  subnet_id
    string    **参数解释：**
    独享引擎所在VPC的子网ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  service_ip
    string    **参数解释：**
    独享引擎的业务面IP
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  service_ipv6
    string    **参数解释：**
    独享引擎的业务面IPV6地址
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  floatIp
    string    **参数解释：**
    独享引擎的管理面IP
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  security_group_ids.[N]
    array<string>    **参数解释：**
    独享引擎ECS绑定的安全组
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  status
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
  run_status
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
  access_status
    integer    **参数解释：**
    独享引擎接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    
    **默认取值：**
    不涉及
  upgradable
    integer    **参数解释：**
    独享引擎是否可升级（0：不可升级，1：可升级）
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 不可升级
     - 1: 可升级
    
    **默认取值：**
    不涉及
  cloudServiceType
    string    **参数解释：**
    云服务代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  resourceType
    string    **参数解释：**
    云服务资源类型
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  resourceSpecCode
    string    **参数解释：**
    云服务资源代码
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  specification
    string    **参数解释：**
    独享引擎ECS规格，如"8vCPUs | 16GB"
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  hosts.[N].id
    string    防护域名ID
  hosts.[N].hostname
    string    防护域名
  volume_type
    string    **参数解释：**
    存储类型（可选）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  cluster_id
    string    **参数解释：**
    存储资源池ID（可选）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  pool_id
    string    **参数解释：**
    独享引擎所在WAF组的ID（仅适用特殊独享模式）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  charge_mode
    integer    **参数解释：**
    '计费模式。0: 包周期；1:按需'
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_status": 0,
  "arch": "x86",
  "charge_mode": 30,
  "cloudServiceType": "hws.service.type.waf",
  "cpu_flavor": "c6.large.4",
  "id": "9ea89e662ba940af932258f510c3cfaf",
  "instancename": "60102527-SVqO",
  "region": "cn-north-7",
  "resourceSpecCode": "waf.instance.professional",
  "resourceType": "hws.resource.type.waf.instance",
  "run_status": 1,
  "security_group_ids": [
    "06294861-8747-42d2-a770-0a6a5dc0df58"
  ],
  "serverId": "e10ceb6a-c59d-4671-88b1-f2ceaccf28da",
  "service_ip": "10.0.1.14",
  "specification": "2vCPUs | 8GB",
  "status": 0,
  "subnet_id": "66d467e1-8826-43e1-8236-62383f0fe4b3",
  "upgradable": 1,
  "vpc_id": "0c32b303-70fc-4afa-bb4e-ec3de412103f",
  "zone": "cn-north-7c"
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
