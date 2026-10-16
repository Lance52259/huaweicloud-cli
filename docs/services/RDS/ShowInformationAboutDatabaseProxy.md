# ShowInformationAboutDatabaseProxy

查询指定实例的数据库代理详细信息。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/proxy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud RDS ShowInformationAboutDatabaseProxy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "master_instance": {
    "available_zones": [
      {
        "code": "az1xahz",
        "description": "可用区1"
      }
    ],
    "cpu_num": 8,
    "id": "49fcbb94435c4d89930e91dcf5884909in03",
    "name": "proxy-hwt-0922-3",
    "status": "normal",
    "weight": 0
  },
  "proxy": {
    " delay_threshold_in_kilobytes ": 30,
    "address": "192.168.0.60",
    "cpu": "4",
    "eip": null,
    "elb_vip": null,
    "mem": "8",
    "mode": "Ha",
    "node_num": 2,
    "nodes": [
      {
        "az_code": "az1xahz",
        "frozen_flag": 0,
        "id": "4fb00607cffd42dc9583ca09863df93cpn03",
        "name": "PROXY-c6ee492784b640e694f1da0201cd82c8po03_1",
        "role": "slave",
        "status": "normal"
      },
      {
        "az_code": "az1xahz",
        "frozen_flag": 0,
        "id": "191f3164f918463bb6aedeb6ba742920pn03",
        "name": "PROXY-c6ee492784b640e694f1da0201cd82c8po03_0",
        "role": "master",
        "status": "normal"
      }
    ],
    "pool_id": "c6ee492784b640e694f1da0201cd82c8po03",
    "pool_status": "normal",
    "port": 3306,
    "status": "open"
  },
  "readonly_instances": [
    {
      "available_zones": [
        {
          "code": "az1xahz",
          "description": "可用区1"
        }
      ],
      "cpu_num": 4,
      "id": "83251d1398594b9fbfc8f1ab8b8228b2in03",
      "name": "replica-a392",
      "status": "normal",
      "weight": 100
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
