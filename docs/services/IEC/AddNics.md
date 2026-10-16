# AddNics

添加网卡。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers/{{instance_id}}/nics`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    边缘实例ID。
  --nic_num
    required    integer    body    待添加网卡数量。
  --security_groups.[N].id
    required    string    body    对象ID，uuid。
  --vpc_id
    required    string    body    虚拟私有云ID。
  --ipv6_bandwidth.id
    optional    string    body    IPv6带宽的ID。
  --ipv6_enable
    optional    boolean    body    是否支持IPv6
    
    取值为true时，标识此网卡支持IPv6。
  --subnet_id
    optional    string    body    子网ID。
    
    当subnet_id提供时，则在该子网下创建nic_num个网卡；
    不输入，则自动分配subnet。
    当添加网卡的VPC为手动规划VPC时，subnet_id必填。
```

## 请求示例

1. 执行 `hcloud IEC AddNics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC AddNics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ipv6_bandwidth": {
      "id": "value"
    },
    "ipv6_enable": true,
    "nic_num": 1,
    "security_groups": [
      {
        "id": "value"
      }
    ],
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "instance_id": "value"
  }
}
```

```bash
hcloud IEC AddNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
