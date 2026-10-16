# ListAuditInstancesLast

查询审计实例列表

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/audit/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    **参数解释**：
    每页查询记录数。
    **约束限制**：
    仅支持大于0的整数
    **取值范围**：
    大于0小于等于1000
    **默认取值**：
    默认值为100
  --offset
    optional    string    query    **参数解释**：
    分页偏移量，从第一条数据偏移offset条数据后开始查询
    **约束限制**：
    仅支持大于等于0的整数
    **取值范围**：
    大于等于0
    **默认取值**：
    默认值为0
```

## 请求示例

```bash
hcloud DBSS ListAuditInstancesLast --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].charge_model
    string    付费模式 
    - Period：包周期
    - Demand：按需。
  instances.[N].comment
    string    备注信息。
  instances.[N].config_num
    integer    配置的数据库总数。
  instances.[N].connect_ip
    string    连接地址。
  instances.[N].connect_ipv6
    string    ipv6连接地址。
  instances.[N].cpu
    integer    CPU个数
  instances.[N].created
    string    创建时间
  instances.[N].database_limit
    integer    支持的数据库总数
  instances.[N].effect
    integer    实例结果状态
    - 1：冻结可释放 
    - 2：冻结不可释放
    - 3：冻结后不可续费
  instances.[N].expired
    string    过期时间
  instances.[N].id
    string    ID
  instances.[N].keep_days
    string    剩余天数
  instances.[N].name
    string    实例别名
  instances.[N].new_version
    string    如果有返回，则需要升级，如果没有，则为null。
  instances.[N].port_id
    string    绑定弹性IP的port ID
  instances.[N].ram
    integer    内存
  instances.[N].region
    string    实例所在region
  instances.[N].remain_days
    string    到期天数
  instances.[N].resource_id
    string    资源ID
  instances.[N].resource_spec_code
    string    实例的规格
  instances.[N].scene
    string    场景
  instances.[N].security_group_id
    string    安全组
  instances.[N].specification
    string    实例规格
  instances.[N].status
    string    实例状态
     - SHUTOFF：已关闭
     - ACTIVE：运行中，允许任何操作 
     - DELETING：删除中，不允许任何操作
     - BUILD：创建中，不允许任何操作
     - DELETED：已删除，不需要展示
     - ERROR：故障，只允许删除
     - HAWAIT：等待备机创建成功，不允许任何操作
     - FROZEN：已冻结，只允许续费、绑定/解绑
     - UPGRADING：升级中，不允许升级操作
  instances.[N].subnet_id
    string    子网ID
  instances.[N].task
    string    任务状态
     - powering-on：正在开启，实例可以绑定、解绑
     - powering-off：正在关闭，实例可以绑定、解绑
     - rebooting：正在重启，实例可以绑定、解绑
     - delete_wait：等待删除，集群与实例不允许任何操作
     - NO_TASK：不展示
  instances.[N].version
    string    实例的当前版本
  instances.[N].vpc_id
    string    虚拟私有云
  instances.[N].zone
    string    可用区
  instances.[N].supported_feature.[N]
    array<string>    功能特性列表
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "charge_model": "Demand",
      "comment": "",
      "config_num": 1,
      "connect_ip": "192.168.0.229",
      "connect_ipv6": null,
      "cpu": 4,
      "created": "2021-04-21 04:37:54",
      "database_limit": 3,
      "effect": null,
      "expired": null,
      "id": "8c53ed03-8ed7-4ff2-ad97-7b2d6d1dd364",
      "keep_days": null,
      "name": "DBSS-Test",
      "new_version": null,
      "port_id": "dc4bd420-e01c-4d12-a7ff-814f17c63079",
      "ram": 16384,
      "region": "cn-cmcc1",
      "remain_days": null,
      "resource_id": "062212d8-8e30-4783-9671-43f3f1f3bb1e",
      "resource_spec_code": "dbss.bypassaudit.low",
      "scene": null,
      "security_group_id": "f0fbec06-bcf6-4c7e-99fa-f0ddfbb1d9bd",
      "specification": "Low | 3 Proxy",
      "status": "ACTIVE",
      "subnet_id": "97ef0bb5-3759-4db4-aa49-0d087ed49ce5",
      "task": "NO_TASK",
      "version": "21.04.16.164614",
      "vpc_id": "76d98391-5abc-46ed-b8a8-f664202cb166",
      "zone": "cn-cmcc1a-01"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
