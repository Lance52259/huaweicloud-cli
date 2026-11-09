# CreateSupabaseApplication

创建Supabase应用。支持两类路径：
1) 同时创建托管的PostgreSQL实例（manage_type=newly_instance）；
2) 关联已有PostgreSQL实例（manage_type=existed_instance）。
异步接口，返回job_id（按需）或order_id（包周期）。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-application/supabases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    保证客户端请求幂等性的标识。32位UUID格式，72小时内唯一。
  --X-Language
    optional    string    header    语言
  --availability_zone
    required    string    body    可用区ID。Single模式下为1个可用区。
  --basic_config.region
    required    string    body    区域ID。
  --basic_config.subnet_id
    required    string    body    子网网络ID。
  --basic_config.vpc_id
    required    string    body    虚拟私有云ID。
  --flavor_ref
    required    string    body    规格码，格式 rds.supabase.{...}。
  --mode
    required    string    body    部署模式。当前仅支持Single。
  --name
    required    string    body    Supabase应用名称，4~64个字符。
  --password
    required    string    body    默认用户supabase的密码。
  --storage_component.enabled
    required    boolean    body    是否启用Storage组件。enabled=false时bucket_name/ak/sk必须全空；enabled=true时全必填。
  --version
    required    string    body    Supabase版本号，格式 x.y.z。
  --basic_config.time_zone
    optional    string    body    UTC时区（可选）。
  --data_vip
    optional    string    body    指定实例内网IP（可选）。IPv4格式。
  --existing_instance.database_name
    optional    string    body    对接的数据库用户名。
  --existing_instance.database_pwd
    optional    string    body    对接的数据库密码。
  --existing_instance.instance_id
    optional    string    body    数据库实例ID（必须为PostgreSQL实例）。
  --manage_type
    optional    string    body    实例纳管方式。默认newly_instance。
  --managed_instance.availability_zone
    optional    string    body    可用区，Single模式下为1个，需与顶层主AZ一致。
  --managed_instance.charge_info.charge_mode
    optional    string    body    计费模式。
    
    取值范围：
    
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
  --managed_instance.charge_info.is_auto_pay
    optional    boolean    body    创建包周期时可指定，表示是否自动从客户的账户中支付，此字段不影响自动续订的支付方式。
    
    - true，为自动支付。
    - false，为手动支付，默认该方式。
  --managed_instance.charge_info.is_auto_renew
    optional    boolean    body    创建包周期实例时可指定，表示是否自动续订，续订的周期和原周期相同，且续订时会自动支付。
    
    - true，为自动续订。
    - false，为不自动续订，默认该方式。
  --managed_instance.charge_info.period_num
    optional    integer    body    “charge_mode”为“prePaid”时生效，且为必选值，指定订购的时间。
    
    取值范围：
    
    当“period_type”为“month”时，取值为1~9。
    当“period_type”为“year”时，取值为1~3。
  --managed_instance.charge_info.period_type
    optional    string    body    订购周期类型。
    
    取值范围：
    
    - month：包月。
    - year：包年。
  --managed_instance.configuration_id
    optional    string    body    参数模板ID（可选）。
  --managed_instance.data_vip
    optional    string    body    内网IP（可选）。
  --managed_instance.datastore.type
    optional    string    body    数据库引擎。
  --managed_instance.datastore.version
    optional    string    body    数据库版本。
  --managed_instance.enterprise_project_id
    optional    string    body    企业项目ID。
  --managed_instance.flavor_ref
    optional    string    body    PG实例规格码。
  --managed_instance.password
    optional    string    body    数据库密码。
  --managed_instance.port
    optional    integer    body    数据库端口，2100~9500，默认5432。
  --managed_instance.security_group_id
    optional    string    body    安全组ID。
  --managed_instance.tags.[N].key
    optional    string    body    标签键。长度为1-128个unicode字符。
    可以包含任何语种字母、数字、空格和_.:=+-@，
    但首尾不能含有空格，不能以sys开头。
  --managed_instance.tags.[N].value
    optional    string    body    标签值。最大长度255个unicode字符。
    可以为空字符串。可以包含任何语种字母、数字、空格和_.:=+-@，
  --managed_instance.volume.size
    optional    integer    body    磁盘大小（GB）。
  --managed_instance.volume.type
    optional    string    body    磁盘类型。
  --security_group_id
    optional    string    body    指定实例所属安全组（可选）。UUID格式。
  --storage_component.ak
    optional    string    body    访问密钥ID，1~32字符。enabled=true时必填。
  --storage_component.bucket_name
    optional    string    body    桶名称，3~64字符。enabled=true时必填。
  --storage_component.sk
    optional    string    body    秘密访问密钥，1~64字符。enabled=true时必填。
  --storage_component.type
    optional    string    body    对象存储类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS CreateSupabaseApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS CreateSupabaseApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availability_zone": "value",
    "basic_config": {
      "region": "value",
      "subnet_id": "value",
      "time_zone": "value",
      "vpc_id": "value"
    },
    "data_vip": "value",
    "existing_instance": {
      "database_name": "value",
      "database_pwd": "value",
      "instance_id": "value"
    },
    "flavor_ref": "value",
    "manage_type": "value",
    "managed_instance": {
      "availability_zone": "value",
      "charge_info": {
        "charge_mode": "value",
        "is_auto_pay": true,
        "is_auto_renew": true,
        "period_num": 1,
        "period_type": "value"
      },
      "configuration_id": "value",
      "data_vip": "value",
      "datastore": {
        "type": "value",
        "version": "value"
      },
      "enterprise_project_id": "value",
      "flavor_ref": "value",
      "password": "value",
      "port": 1,
      "security_group_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "volume": {
        "size": 1,
        "type": "value"
      }
    },
    "mode": "value",
    "name": "value",
    "password": "value",
    "security_group_id": "value",
    "storage_component": {
      "ak": "value",
      "bucket_name": "value",
      "enabled": true,
      "sk": "value",
      "type": "value"
    },
    "version": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS CreateSupabaseApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "application_id": "3a1f7fc8-3307-42a7-aa6f-42c8b9b8f8c5",
  "instance_id": "490a4a08-ef4b-44c5-94be-3051ef9e4fce",
  "instance_job_id": "0e2eda62-1d42-4d64-a9d1-4e9aa9cd994f",
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d",
  "order_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
