# ListFlavorsResize

查询数据库可变更规格接口

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/flavors-resize`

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
    required    string    path    实例id
```

## 请求示例

```bash
hcloud RDS ListFlavorsResize --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavor_groups": [
    {
      "compute_flavors": [
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.medium.2",
          "id": "400fd0df-0502-34f1-99be-ccf2a04241ae",
          "ram": "2",
          "vcpus": "1"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.large.2",
          "id": "b7adc282-7efb-37d3-9e34-afb8279b5436",
          "ram": "4",
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.large.4",
          "id": "42a4a62c-5fa8-3cd8-9856-51ebcca6e2a8",
          "ram": "8",
          "vcpus": "2"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.xlarge.2",
          "id": "9cbf4c9f-413b-3d07-bd4c-3b9432c0e662",
          "ram": "8",
          "vcpus": "4"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.xlarge.4",
          "id": "4937f920-ba42-37a8-a375-ab46ef030814",
          "ram": "16",
          "vcpus": "4"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.2xlarge.2",
          "id": "32a8aa95-72cc-34c7-873b-827e23f3ccec",
          "ram": "16",
          "vcpus": "8"
        },
        {
          "az_status": {
            "cn-southwest-244b": "normal"
          },
          "code": "rds.pg.n1.2xlarge.4",
          "id": "98c033ca-a0f2-34be-8b27-c5dda5e6bee1",
          "ram": "32",
          "vcpus": "8"
        }
      ],
      "group_type": "general"
    }
  ]
}
```
### 错误响应示例（HTTP 500）

```json
{
  " error_msg": "server error.",
  "error_code": "DBS. 200005"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
