# CreateDisasterRecovery

搭建实例与特定实例的容灾关系。 该接口需要对搭建容灾关系的两个实例分别各调用一次，2次接口都调用成功才能成功搭建容灾关系。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/construction`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --alias
    required    string    body    搭建容灾关系的别名。
  --disaster_recovery_instance.id
    required    string    body    容灾实例的ID。
  --disaster_recovery_instance.node_ips.[N]
    required    array<string>    body    与当前实例建立容灾关系实例的所有节点的IP列表。
  --disaster_recovery_instance.region_code
    required    string    body    容灾实例所在Region的code。
  --disaster_recovery_instance.subnet_cidrs.[N]
    required    array<string>    body    与当前实例建立容灾关系实例所在子网的CIDR列表。
  --instance_role
    required    string    body    指定当前实例的容灾角色。取值为master或slave，表示在容灾关系中角色为主或备。
  --password
    required    string    body    建立容灾关系所需要的容灾密码，搭建同一容灾关系的两次调用容灾密码必须保持一致。 容灾密码为容灾集群内部数据通信所用，不能用于客户端连接使用。
  --id
    optional    string    body    容灾ID。
    对容灾角色为主的实例下发搭建容灾接口时不传该参数，接口成功响应后返回生成的容灾ID。
    对容灾角色为备的实例下发建容灾接口时必传该参数，且必须与上述生成的容灾ID保持一致。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CreateDisasterRecovery --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CreateDisasterRecovery --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alias": "value",
    "disaster_recovery_instance": {
      "id": "value",
      "node_ips": [
        {}
      ],
      "region_code": "value",
      "subnet_cidrs": [
        {}
      ]
    },
    "id": "value",
    "instance_role": "value",
    "password": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CreateDisasterRecovery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    搭建容灾关系的工作ID。
  disaster_recovery_id
    string    容灾ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "disaster_recovery_id": "81f9b466-d6e0-4325-bc3e-18ba3d0d905f",
  "job_id": "58b7579a-efea-3713-887c-4694234cbdc3"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
