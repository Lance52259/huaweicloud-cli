# CreateProjectVpcChannelSyncs

同步VPC通道到多个实例。注意：实例特性vpc_name_modifiable配置为off时才可使用。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apic/vpc-channels/syncs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --force_sync
    optional    boolean    body    是否强制同步，默认不强制同步
  --instance_ids.[N]
    optional    array<string>    body    新增关联的实例列表
  --vpc_channel_id
    optional    string    body    VPC通道编号
```

## 请求示例

1. 执行 `hcloud ROMA CreateProjectVpcChannelSyncs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA CreateProjectVpcChannelSyncs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "force_sync": true,
    "instance_ids": [
      {}
    ],
    "vpc_channel_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ROMA CreateProjectVpcChannelSyncs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  project_vpc_channels.[N]
    array<string>    项目VPC通道列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "project_vpc_channels": [
    {
      "balance_strategy": 1,
      "instance_id": "eea73cde015940908ae0117d67bf7330",
      "instance_name": "test1",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    },
    {
      "balance_strategy": 1,
      "instance_id": "ddd73cde017890908ae0117d67bf7330",
      "instance_name": "test2",
      "member_groups": [
        {
          "create_time": "2021-08-30T14:02:25Z",
          "member_group_id": "ec79066c6f6f462e91ff3f17f0e43f2a",
          "member_group_name": "test",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-30T14:02:25Z"
        },
        {
          "create_time": "2021-08-04T06:03:47Z",
          "member_group_id": "5b26a82cd18547f3ada54b3cfa641df9",
          "member_group_name": "default",
          "member_group_remark": "",
          "member_group_weight": 1,
          "update_time": "2021-08-04T06:03:47Z"
        }
      ],
      "member_type": "ip",
      "name": "VPC_demo",
      "port": 22,
      "type": 2,
      "vpc_health_config": {
        "enable_client_ssl": false,
        "http_code": "200",
        "path": "/vpc/demo",
        "port": 22,
        "protocol": "http",
        "threshold_abnormal": 5,
        "threshold_normal": 2,
        "time_interval": 10,
        "timeout": 5
      }
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
