# ListDbEncryptInstances

列举数据库加密实例

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/db-encrypt/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DBSS ListDbEncryptInstances --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  clusters.[N].activate_info.dsc_proxy_domain_name
    string    代理DOMAIN名称
  clusters.[N].activate_info.dsc_proxy_ip
    string    代理IP
  clusters.[N].activate_info.dsc_proxy_port
    integer    代理端口
  clusters.[N].activate_info.master_node_id
    string    主节点ID
  clusters.[N].activate_info.slave_node_id
    string    备节点ID
  clusters.[N].charge_model
    string    计费模式 
    - Period：包周期 
    - Demand：按需
  clusters.[N].comment
    string    备注信息
  clusters.[N].created
    integer    创建时间
  clusters.[N].deploy_mode
    string    部署方式 
    - CLOUD：云上 
    - OUTSIDE：云外
  clusters.[N].detail.server.[N].connect_ip
    string    连接IP
  clusters.[N].detail.server.[N].cpu
    string    CPU数
  clusters.[N].detail.server.[N].created
    string    创建时间
  clusters.[N].detail.server.[N].description
    string    描述
  clusters.[N].detail.server.[N].effect
    integer    实例冻结状态 
    - 1：冻结可释放 （默认） 
    - 2：冻结不可释放 
    - 3：冻结后不可续费
  clusters.[N].detail.server.[N].instance_id
    string    实例ID
  clusters.[N].detail.server.[N].is_active
    integer    双机实例HA中用来标注实例为主机还是备机,
    - 0：主机 
    - 1：备机
  clusters.[N].detail.server.[N].name
    string    实例名称
  clusters.[N].detail.server.[N].ram
    string    内存大小
  clusters.[N].detail.server.[N].region
    string    所属REGION
  clusters.[N].detail.server.[N].resource_spec_code
    string    实例所属规格编码
  clusters.[N].detail.server.[N].scene
    string    冻结场景  - POLICE：公安冻结  - ILLEGAL：违规冻结  - VERIFY：未实名认证冻结  - PARTNER：合作伙伴冻结 - ARREAR：普通冻结（普通）
  clusters.[N].detail.server.[N].security_group_id
    string    安全组ID
  clusters.[N].detail.server.[N].specification
    string    资源规格类型编码
  clusters.[N].detail.server.[N].status
    string    实例状态
  clusters.[N].detail.server.[N].subnet_id
    string    子网ID
  clusters.[N].detail.server.[N].task_status
    string    实例处理中状态
  clusters.[N].detail.server.[N].update_status
    string    升级状态 
    - SUCCESS：成功 
    - FAILED：失败 
    - UPGRADING：升级中
  clusters.[N].detail.server.[N].version
    string    版本号
  clusters.[N].detail.server.[N].vpc_id
    string    VPC ID
  clusters.[N].detail.server.[N].zone
    string    所属区域
  clusters.[N].detail.server.[N].server_id
    string    服务器ID
  clusters.[N].detail.total
    integer    数量
  clusters.[N].enterprise_project_id
    string    企业项目ID
  clusters.[N].expired
    integer    过期时间
  clusters.[N].float_ip
    string    浮动IP
  clusters.[N].instance_id
    string    实例ID
  clusters.[N].is_active_standby
    boolean    是否激活备用
  clusters.[N].keep_days
    string    使用天数
  clusters.[N].name
    string    实例名称
  clusters.[N].new_version
    string    最新版本
  clusters.[N].public_ip
    string    公网IP
  clusters.[N].remain_days
    string    剩余天数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "clusters": [
    {
      "activate_info": null,
      "charge_model": "Period",
      "comment": null,
      "created": 1755487577000,
      "deploy_mode": "CLOUD",
      "detail": {
        "server": [
          {
            "connect_ip": "10.0.245.7",
            "cpu": "8",
            "created": "2025-08-18 11:19:00",
            "description": null,
            "effect": null,
            "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
            "is_active": 1,
            "name": "DBSS-Gujiami815-HA-2",
            "ram": "16384",
            "region": "cn-north-7",
            "resource_spec_code": "dbss.encrypt.high",
            "scene": null,
            "security_group_id": "9e033f2d-04a5-4bdc-858e-17e31599d052",
            "server_id": "c4a7e5cf-3f2f-4fe3-9d1e-c022d3f54b9c",
            "specification": "dbss.encrypt.high",
            "status": "ACTIVE",
            "subnet_id": "cbed162e-045a-4afd-aa2b-0da11219989c",
            "task_status": "NO_TASK",
            "update_status": null,
            "version": null,
            "vpc_id": "21f3dac4-f460-4173-ba5e-cb7a0d528605",
            "zone": "cn-north-7c"
          },
          {
            "connect_ip": "10.0.65.132",
            "cpu": "8",
            "created": "2025-08-18 11:19:00",
            "description": null,
            "effect": null,
            "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
            "is_active": 0,
            "name": "DBSS-Gujiami815-HA-1",
            "ram": "16384",
            "region": "cn-north-7",
            "resource_spec_code": "dbss.encrypt.high",
            "scene": null,
            "security_group_id": "9e033f2d-04a5-4bdc-858e-17e31599d052",
            "server_id": "b5fdb858-b26d-4250-8c20-1ecc48d20a93",
            "specification": "dbss.encrypt.high",
            "status": "ACTIVE",
            "subnet_id": "cbed162e-045a-4afd-aa2b-0da11219989c",
            "task_status": "NO_TASK",
            "update_status": null,
            "version": null,
            "vpc_id": "21f3dac4-f460-4173-ba5e-cb7a0d528605",
            "zone": "cn-north-7c"
          }
        ],
        "total": 2
      },
      "enterprise_project_id": "0",
      "expired": 1758182399000,
      "float_ip": "10.0.52.243",
      "instance_id": "2d4a65d9c549dfbc1b5fa20bdb4f2aae",
      "is_active_standby": true,
      "keep_days": "26",
      "name": "DBSS-Gujiami815",
      "new_version": null,
      "public_ip": "100.95.153.102",
      "remain_days": "24"
    }
  ]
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
### 错误响应示例（HTTP 401）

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
