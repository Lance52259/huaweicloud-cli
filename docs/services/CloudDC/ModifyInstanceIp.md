# ModifyInstanceIp

用户可选择指定的 iMetal 实例，修改ip。

接口约束：iMetal 实例处于就绪状态（已调测成功）或修改ip失败同时为下电状态。

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{id}}/ip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    imetal instance id
  --nics.[N].ip_address
    optional    string    body    创建网卡指定静态IP，批量安装时，该参数不生效。不填或空字符串，默认在子网（subnet）中自动分配一个未使用的IP作网卡的IP地址。若指定IP地址，该IP地址必须在子网（subnet）对应的网段内，且未被使用。
  --nics.[N].subnet_id
    optional    string    body    创建网卡所属 CloudDCN 子网 ID，可通过 CloudDCN API 查询：https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html。
  --vpc_id
    optional    string    body    创建网卡所属的 VPC ID，可通过 VPC API 查询：https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html。
```

## 请求示例

1. 执行 `hcloud CloudDC ModifyInstanceIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ModifyInstanceIp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "value",
        "subnet_id": "value"
      }
    ],
    "vpc_id": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CloudDC ModifyInstanceIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
