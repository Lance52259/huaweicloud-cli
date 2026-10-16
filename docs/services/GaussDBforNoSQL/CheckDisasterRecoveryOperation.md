# CheckDisasterRecoveryOperation

校验实例是否可以与指定实例建立/解除容灾关系。若接口返回成功，表示可以与指定实例建立/解除容灾关系。
该接口需要对建立/解除容灾关系的两个实例各调用一次，2次调用都响应成功才能进行容灾关系的搭建/解除。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/disaster-recovery/precheck`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --operation
    required    string    body    指定预校验的具体容灾操作。
  --disaster_recovery_instance.node_ips.[N]
    optional    array<string>    body    与当前实例建立容灾关系实例的节点IP列表。
  --disaster_recovery_instance.spec_code
    optional    string    body    与当前实例建立容灾关系实例的规格码。
  --disaster_recovery_instance.vpc_cidr
    optional    string    body    与当前实例建立容灾关系实例的vpc网段。
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL CheckDisasterRecoveryOperation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL CheckDisasterRecoveryOperation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "disaster_recovery_instance": {
      "node_ips": [
        {}
      ],
      "spec_code": "value",
      "vpc_cidr": "value"
    },
    "operation": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL CheckDisasterRecoveryOperation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
